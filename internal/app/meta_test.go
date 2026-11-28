package app

import (
	"testing"

	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/store"
)

// newTestService makes a service that keeps its settings in a directory of
// its own, so that the tests do not touch the settings of the user.
func newTestService(t *testing.T) (*RepoService, *store.Store) {
	t.Helper()
	st, err := store.NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service := &RepoService{}
	service.once.Do(func() {
		service.store = st
	})
	return service, st
}

func TestSetTagBatchPutsAndTakesLabels(t *testing.T) {
	service, st := newTestService(t)
	project := model.Project{
		Path:   "/a/one",
		Name:   "one",
		Remote: "https://github.com/acme/one.git",
		Owner:  "acme",
	}
	service.remember(project)
	// A rule that puts a label on the projects of acme.
	if _, err := st.SaveTagRule(model.TagRule{
		ID:       "rule-company",
		Tag:      "公司项目",
		Field:    ruleOwner,
		Patterns: []string{"acme"},
		Enabled:  true,
	}); err != nil {
		t.Fatal(err)
	}

	if err := service.SetTagBatch([]string{project.Path}, "个人项目", true); err != nil {
		t.Fatal(err)
	}
	tags := service.tagsFor(project)
	if !containsString(tags.merged, "个人项目") {
		t.Errorf("the label should be on: %v", tags.merged)
	}
	if !containsString(tags.merged, "公司项目") {
		t.Errorf("the rule should have put its label on: %v", tags.merged)
	}

	// Taking a label that a rule put on is remembered, so that the rule
	// does not put it on again.
	if err := service.SetTagBatch([]string{project.Path}, "公司项目", false); err != nil {
		t.Fatal(err)
	}
	tags = service.tagsFor(project)
	if containsString(tags.merged, "公司项目") {
		t.Errorf("the label should be off: %v", tags.merged)
	}
	if !containsString(tags.off, "公司项目") {
		t.Errorf("the turning off should be remembered: %v", tags.off)
	}
	if !containsString(tags.merged, "个人项目") {
		t.Errorf("the other label should still be on: %v", tags.merged)
	}

	// Putting it on again takes the turning off away.
	if err := service.SetTagBatch([]string{project.Path}, "公司项目", true); err != nil {
		t.Fatal(err)
	}
	tags = service.tagsFor(project)
	if !containsString(tags.merged, "公司项目") {
		t.Errorf("the label should be on again: %v", tags.merged)
	}
	if containsString(tags.off, "公司项目") {
		t.Errorf("the turning off should be gone: %v", tags.off)
	}
}
