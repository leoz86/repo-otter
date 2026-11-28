package app

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"github.com/qiawen/repo-otter/internal/gitx"
	"github.com/qiawen/repo-otter/internal/model"
)

// The places a rule can look at.
const (
	// ruleRemote looks at the address of the remote repository.
	ruleRemote = model.RuleRemote
	// ruleOwner looks at the user or the organisation the repository
	// belongs to: the part between the name of the server and the name of
	// the repository. It is the same on github, on gitee and on gitlab.
	ruleOwner = model.RuleOwner
	// rulePath looks at where the project is on this machine.
	rulePath = model.RulePath
	// ruleAny looks at all of them.
	ruleAny = model.RuleAny
)

// ruleField is where the rule looks.
func ruleField(r model.TagRule) string {
	switch r.Field {
	case ruleOwner:
		return ruleOwner
	case rulePath:
		return rulePath
	case ruleAny:
		return ruleAny
	default:
		return ruleRemote
	}
}

// ruleMatches tells whether the rule matches the project.
func ruleMatches(r model.TagRule, p model.Project) bool {
	if !r.Enabled || strings.TrimSpace(r.Tag) == "" {
		return false
	}
	patterns := cleanPatterns(r.Patterns)
	if len(patterns) == 0 {
		return false
	}
	for _, pattern := range patterns {
		switch ruleField(r) {
		case rulePath:
			if containsFold(p.Path, pattern) {
				return true
			}
		case ruleOwner:
			if ownerMatches(p, pattern) {
				return true
			}
		case ruleAny:
			if matchesAnyFold(remoteForms(p), pattern) ||
				ownerMatches(p, pattern) ||
				containsFold(p.Path, pattern) {
				return true
			}
		default:
			if matchesAnyFold(remoteForms(p), pattern) {
				return true
			}
		}
	}
	return false
}

// ownerMatches tells whether the user or the organisation the repository
// belongs to is the one the pattern names. The name is taken whole, for it
// is the same on every server: zhangsan on github is zhangsan on gitee too.
func ownerMatches(p model.Project, pattern string) bool {
	if pattern == "" {
		return false
	}
	_, owner, _ := gitx.SplitRemote(p.Remote)
	if owner == "" {
		return false
	}
	return strings.EqualFold(owner, pattern)
}

// remoteForms are the ways the address of a remote repository is written.
// The same repository is written in more than one way: "git@host:owner/repo"
// by ssh, and "https://host/owner/repo" in the browser. A rule that says
// "host/owner" should match both of them.
func remoteForms(p model.Project) []string {
	forms := []string{p.Remote, p.RemoteWeb}
	host, owner, repo := gitx.SplitRemote(p.Remote)
	if host != "" && repo != "" {
		forms = append(forms, host+"/"+owner+"/"+repo)
	}
	return forms
}

// matchesAnyFold tells whether one of the texts holds the pattern.
func matchesAnyFold(texts []string, pattern string) bool {
	for _, text := range texts {
		if containsFold(text, pattern) {
			return true
		}
	}
	return false
}

// cleanPatterns takes the spaces away from the patterns, and the empty
// ones out.
func cleanPatterns(patterns []string) []string {
	out := make([]string, 0, len(patterns))
	seen := map[string]bool{}
	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" || seen[pattern] {
			continue
		}
		seen[pattern] = true
		out = append(out, pattern)
	}
	return out
}

// containsFold tells whether the text holds the pattern, ignoring the case
// of both.
func containsFold(text, pattern string) bool {
	if pattern == "" {
		return false
	}
	return strings.Contains(strings.ToLower(text), strings.ToLower(pattern))
}

// containsString tells whether the list holds the item.
func containsString(list []string, item string) bool {
	for _, value := range list {
		if value == item {
			return true
		}
	}
	return false
}

// newRuleID gives a rule an address of its own.
func newRuleID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "rule"
	}
	return "rule-" + hex.EncodeToString(buf)
}

// TagRules returns the rules of the user, with how many projects each one
// matches right now.
func (s *RepoService) TagRules() []model.TagRule {
	if err := s.setup(); err != nil {
		return nil
	}
	rules := s.store.TagRules()
	projects := s.allCachedProjects()
	for i := range rules {
		count := 0
		for _, p := range projects {
			if ruleMatches(rules[i], p) {
				count++
			}
		}
		rules[i].Matches = count
	}
	return rules
}

// SaveTagRule puts a rule in, or changes one that is already there.
func (s *RepoService) SaveTagRule(rule model.TagRule) (model.TagRule, error) {
	if err := s.setup(); err != nil {
		return model.TagRule{}, err
	}
	rule.Tag = trimSpace(rule.Tag)
	if rule.Tag == "" {
		return model.TagRule{}, errEmptyTagName
	}
	rule.Field = normalizeRuleField(rule.Field)
	rule.Patterns = cleanPatterns(rule.Patterns)
	if len(rule.Patterns) == 0 {
		return model.TagRule{}, errEmptyRulePatterns
	}
	if rule.ID == "" {
		rule.ID = newRuleID()
	}
	return s.store.SaveTagRule(rule)
}

// DeleteTagRule takes a rule away.
func (s *RepoService) DeleteTagRule(id string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.DeleteTagRule(id)
}

// normalizeRuleField makes sure the field of a rule is one the app knows.
func normalizeRuleField(field string) string {
	switch field {
	case ruleOwner:
		return ruleOwner
	case rulePath:
		return rulePath
	case ruleAny:
		return ruleAny
	default:
		return ruleRemote
	}
}

// tagSet is the labels of a project: what the user put on by hand, what
// the rules put on, and what the user turned off.
type tagSet struct {
	// merged is every label the project has.
	merged []string
	// manual is the labels the user put on by hand.
	manual []string
	// auto is the labels the rules put on.
	auto []string
	// off is the labels the user turned off.
	off []string
}

// tagsFor works out the labels of the project.
func (s *RepoService) tagsFor(p model.Project) tagSet {
	auto := s.autoTags(p)
	off := s.store.TagOff(p.Path)
	manual := s.store.ProjectTags(p.Path)

	merged := make([]string, 0, len(manual)+len(auto))
	seen := map[string]bool{}
	for _, tag := range manual {
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		merged = append(merged, tag)
	}
	for _, tag := range auto {
		if tag == "" || seen[tag] || containsString(off, tag) {
			continue
		}
		seen[tag] = true
		merged = append(merged, tag)
	}
	return tagSet{merged: merged, manual: manual, auto: auto, off: off}
}

// autoTags are the labels the rules put on the project.
func (s *RepoService) autoTags(p model.Project) []string {
	rules := s.store.TagRules()
	var out []string
	for _, rule := range rules {
		if ruleMatches(rule, p) {
			out = append(out, rule.Tag)
		}
	}
	return model.Dedupe(out)
}

// applyTags puts the labels of the project on it.
func (s *RepoService) applyTags(p *model.Project) {
	tags := s.tagsFor(*p)
	p.Tags = tags.merged
	p.ManualTags = tags.manual
	p.AutoTags = tags.auto
	p.OffTags = tags.off
}
