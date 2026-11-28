package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/qiawen/repo-otter/internal/model"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestStoreKeepsTheNote(t *testing.T) {
	st := newTestStore(t)
	if err := st.SetNote("/a/one", "客户 A 的定制版"); err != nil {
		t.Fatal(err)
	}
	if note := st.Note("/a/one"); note != "客户 A 的定制版" {
		t.Errorf("note = %q, want 客户 A 的定制版", note)
	}
	// An empty note takes the note away.
	if err := st.SetNote("/a/one", "   "); err != nil {
		t.Fatal(err)
	}
	if note := st.Note("/a/one"); note != "" {
		t.Errorf("note = %q, want it to be gone", note)
	}
}

func TestStoreKeepsThePinnedProjects(t *testing.T) {
	st := newTestStore(t)
	if err := st.SetPinned("/a/one", true); err != nil {
		t.Fatal(err)
	}
	if !st.IsPinned("/a/one") {
		t.Error("the project should be pinned")
	}
	if err := st.SetPinned("/a/one", false); err != nil {
		t.Fatal(err)
	}
	if st.IsPinned("/a/one") {
		t.Error("the project should not be pinned any more")
	}
}

func TestStoreKeepsWhenAProjectWasOpened(t *testing.T) {
	st := newTestStore(t)
	if err := st.MarkOpened("/a/one"); err != nil {
		t.Fatal(err)
	}
	opened := st.OpenedPaths()
	if _, ok := opened["/a/one"]; !ok {
		t.Fatal("the project should be among the ones that were opened")
	}
	if time.Since(opened["/a/one"]) > time.Minute {
		t.Error("the time of the opening should be now")
	}
}

func TestStoreKeepsTheStates(t *testing.T) {
	st := newTestStore(t)
	if err := st.SaveStates([]model.ProjectState{
		{Path: "/a/one", Dirty: true, Changed: 3},
		{Path: "/a/two", Unpushed: 2},
	}); err != nil {
		t.Fatal(err)
	}
	states := st.States()
	if len(states) != 2 {
		t.Fatalf("got %d states, want 2", len(states))
	}
	if !states["/a/one"].Dirty || states["/a/one"].Changed != 3 {
		t.Errorf("the first state = %+v", states["/a/one"])
	}
	if states["/a/two"].Unpushed != 2 {
		t.Errorf("the second state = %+v", states["/a/two"])
	}
}

func TestStoreForgetsWhatIsUnderARemovedDirectory(t *testing.T) {
	dir := t.TempDir()
	st, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "workspace")
	inside := filepath.Join(root, "one")
	if err := st.SetNote(inside, "记下的事"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPinned(inside, true); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkOpened(inside); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveState(model.ProjectState{Path: inside, Dirty: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRoot(root); err != nil {
		t.Fatal(err)
	}
	if err := st.RemoveRoot(root); err != nil {
		t.Fatal(err)
	}
	if note := st.Note(inside); note != "" {
		t.Errorf("the note should be gone, got %q", note)
	}
	if st.IsPinned(inside) {
		t.Error("the project should not be pinned any more")
	}
	if len(st.OpenedPaths()) != 0 {
		t.Error("the project should not be among the ones that were opened")
	}
	if len(st.States()) != 0 {
		t.Error("the state should be gone")
	}
}
