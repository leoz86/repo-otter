package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/qiawen/repo-otter/internal/model"
	storepkg "github.com/qiawen/repo-otter/internal/store"
)

func testService(t *testing.T) (*RepoService, *storepkg.Store) {
	t.Helper()
	return newTestService(t)
}

func TestRuleMatchesTheRemote(t *testing.T) {
	project := model.Project{
		Path:      "/Users/me/work/api",
		Remote:    "git@github.com:acme/api.git",
		RemoteWeb: "https://github.com/acme/api",
	}
	rule := model.TagRule{
		Tag:      "公司项目",
		Field:    ruleRemote,
		Enabled:  true,
		Patterns: []string{"github.com/acme"},
	}
	if !ruleMatches(rule, project) {
		t.Error("the rule did not match the address of the remote")
	}
	// The case does not matter.
	rule.Patterns = []string{"GitHub.com/ACME"}
	if !ruleMatches(rule, project) {
		t.Error("the rule did not match, though the case was different")
	}
	// Several patterns are enough: any one of them matches.
	rule.Patterns = []string{"github.com/other", "github.com/acme"}
	if !ruleMatches(rule, project) {
		t.Error("the rule did not match, though one of the patterns did")
	}
	// A pattern of another company does not match.
	rule.Patterns = []string{"github.com/other"}
	if ruleMatches(rule, project) {
		t.Error("the rule matched a project of another company")
	}
	// A rule that is off does not match.
	rule.Enabled = false
	if ruleMatches(rule, project) {
		t.Error("the rule that was off still matched")
	}
}

func TestRuleMatchesThePath(t *testing.T) {
	project := model.Project{Path: "/Users/me/work/personal/site"}
	rule := model.TagRule{
		Tag:      "个人项目",
		Field:    rulePath,
		Enabled:  true,
		Patterns: []string{"work/personal"},
	}
	if !ruleMatches(rule, project) {
		t.Error("the rule did not match the path of the project")
	}
	// The path alone does not match a rule that looks at the remote.
	rule.Field = ruleRemote
	if ruleMatches(rule, project) {
		t.Error("the rule that looks at the remote matched a path")
	}
	// A rule that looks at both matches either of them.
	rule.Field = ruleAny
	if !ruleMatches(rule, project) {
		t.Error("the rule that looks at both did not match the path")
	}
}

func TestRulesPutLabelsOnProjects(t *testing.T) {
	service, store := testService(t)

	project := model.Project{
		Path:      "/Users/me/work/acme/api",
		Remote:    "git@github.com:acme/api.git",
		RemoteWeb: "https://github.com/acme/api",
	}
	company := model.TagRule{
		Tag:      "公司项目",
		Field:    ruleRemote,
		Enabled:  true,
		Patterns: []string{"github.com/acme"},
	}
	saved, err := service.SaveTagRule(company)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" {
		t.Error("the rule was saved without an address")
	}

	tags := service.tagsFor(project)
	if len(tags.merged) != 1 || tags.merged[0] != "公司项目" {
		t.Errorf("labels = %v, want [公司项目]", tags.merged)
	}
	if len(tags.auto) != 1 {
		t.Errorf("labels of the rules = %v, want one", tags.auto)
	}

	// A label the user put on by hand is kept as well.
	if err := store.SetProjectTags(project.Path, []string{"开源项目"}, nil); err != nil {
		t.Fatal(err)
	}
	tags = service.tagsFor(project)
	if len(tags.merged) != 2 {
		t.Errorf("labels = %v, want two", tags.merged)
	}

	// A label of a rule that the user turns off stays off.
	if err := store.SetProjectTags(project.Path, []string{"开源项目"}, []string{"公司项目"}); err != nil {
		t.Fatal(err)
	}
	tags = service.tagsFor(project)
	if len(tags.merged) != 1 || tags.merged[0] != "开源项目" {
		t.Errorf("labels = %v, want [开源项目]", tags.merged)
	}
}

func TestRuleMatchesTheOwnerOfTheRepository(t *testing.T) {
	// The owner is the user or the organisation the repository belongs to.
	// It is written the same way on github, on gitee and on gitlab.
	projects := []model.Project{
		{Path: "/a", Remote: "git@github.com:zhangsan/site.git"},
		{Path: "/b", Remote: "https://gitee.com/zhangsan/site.git"},
		{Path: "/c", Remote: "git@gitlab.com:acme/api.git"},
	}
	rule := model.TagRule{
		Tag:      "个人项目",
		Field:    ruleOwner,
		Enabled:  true,
		Patterns: []string{"zhangsan"},
	}
	for _, p := range projects[:2] {
		if !ruleMatches(rule, p) {
			t.Errorf("the rule did not match %q", p.Remote)
		}
	}
	if ruleMatches(rule, projects[2]) {
		t.Error("the rule matched the repository of another owner")
	}
	// The name has to be the whole one.
	rule.Patterns = []string{"zhang"}
	if ruleMatches(rule, projects[0]) {
		t.Error("the rule matched a part of the name")
	}
	// The case does not matter.
	rule.Patterns = []string{"ZhangSan"}
	if !ruleMatches(rule, projects[0]) {
		t.Error("the rule did not match, though the case was different")
	}
}

func TestRulesTellHowManyProjectsTheyMatch(t *testing.T) {
	service, store := testService(t)
	if _, err := service.SaveTagRule(model.TagRule{
		Tag:      "公司项目",
		Field:    ruleRemote,
		Enabled:  true,
		Patterns: []string{"github.com/acme"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveScan(model.ScanCache{
		Path: "/root",
		Projects: []model.Project{
			{Path: "/a", Remote: "git@github.com:acme/api.git"},
			{Path: "/b", Remote: "git@github.com:acme/web.git"},
			{Path: "/c", Remote: "git@github.com:other/tool.git"},
		},
	}); err != nil {
		t.Fatal(err)
	}

	rules := service.TagRules()
	if len(rules) != 1 {
		t.Fatalf("rules = %v, want one", rules)
	}
	if rules[0].Matches != 2 {
		t.Errorf("the rule matches %d projects, want 2", rules[0].Matches)
	}
}

func TestDeletingATagTakesItsRulesWithIt(t *testing.T) {
	service, store := testService(t)
	if _, err := service.SaveTagRule(model.TagRule{
		Tag:      "公司项目",
		Field:    ruleRemote,
		Enabled:  true,
		Patterns: []string{"github.com/acme"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteTag("公司项目"); err != nil {
		t.Fatal(err)
	}
	if len(store.TagRules()) != 0 {
		t.Errorf("rules = %v, want none", store.TagRules())
	}
}

func TestARuleNeedsAKeyword(t *testing.T) {
	service, _ := testService(t)
	if _, err := service.SaveTagRule(model.TagRule{Tag: "公司项目", Enabled: true}); err == nil {
		t.Error("a rule without a keyword was saved")
	}
	if _, err := service.SaveTagRule(model.TagRule{Enabled: true, Patterns: []string{"acme"}}); err == nil {
		t.Error("a rule without a label was saved")
	}
}

func TestTheLabelsAreTheUsersOwn(t *testing.T) {
	service, store := testService(t)
	// The app starts with no labels at all.
	if len(store.Tags()) != 0 {
		t.Errorf("labels = %v, want none", store.Tags())
	}
	// The labels the app used to ship with are taken away when the
	// settings are read.
	dir := t.TempDir()
	old := `{"tags":[{"name":"个人项目","color":"#6366f1","builtin":true},
	  {"name":"我的标签","color":"#10b981"}]}`
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := storepkg.NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	tags := loaded.Tags()
	if len(tags) != 1 || tags[0].Name != "我的标签" {
		t.Errorf("labels = %v, want only the one of the user", tags)
	}
	_ = service
}

func TestALabelHasAColorAndAnIcon(t *testing.T) {
	service, store := testService(t)
	tag, err := service.CreateTag("个人项目", "#6366f1", "user")
	if err != nil {
		t.Fatal(err)
	}
	if tag.Icon != "user" {
		t.Errorf("icon = %q, want user", tag.Icon)
	}
	// The label is changed later on.
	updated, err := service.UpdateTag("个人项目", "#10b981", "rocket")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Color != "#10b981" || updated.Icon != "rocket" {
		t.Errorf("label = %+v, want the new color and icon", updated)
	}
	if len(store.Tags()) != 1 {
		t.Errorf("labels = %v, want one", store.Tags())
	}
}
