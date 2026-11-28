package app

import (
	"time"

	"github.com/qiawen/repo-otter/internal/model"
)

// metaMap is what the app keeps about every project, read in one go.
func (s *RepoService) metaMap() map[string]model.ProjectMeta {
	notes := s.store.Notes()
	pinned := s.store.PinnedPaths()
	opened := s.store.OpenedPaths()
	states := s.store.States()

	out := make(map[string]model.ProjectMeta, len(notes)+len(pinned)+len(opened)+len(states))
	for path, note := range notes {
		meta := out[path]
		meta.Note = note
		out[path] = meta
	}
	for path, on := range pinned {
		if !on {
			continue
		}
		meta := out[path]
		meta.Pinned = true
		out[path] = meta
	}
	for path, when := range opened {
		meta := out[path]
		meta.LastOpened = when.UTC().Format(time.RFC3339)
		out[path] = meta
	}
	for path, state := range states {
		meta := out[path]
		copied := state
		meta.State = &copied
		out[path] = meta
	}
	return out
}

// applyMeta puts what the app keeps about the projects on them.
func (s *RepoService) applyMeta(projects []model.Project) {
	metas := s.metaMap()
	for i := range projects {
		applyOneMeta(metas, &projects[i])
	}
}

// applyOneMeta puts what the app keeps about one project on it.
func applyOneMeta(metas map[string]model.ProjectMeta, p *model.Project) {
	meta, ok := metas[p.Path]
	if !ok {
		return
	}
	p.Note = meta.Note
	p.Pinned = meta.Pinned
	p.LastOpened = meta.LastOpened
	p.State = meta.State
}

// SetNote keeps what the user wrote about the project at path.
func (s *RepoService) SetNote(path string, note string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.SetNote(path, note)
}

// SetPinned keeps the project at path at the top of the list, or takes it
// off the top.
func (s *RepoService) SetPinned(path string, pinned bool) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.SetPinned(path, pinned)
}

// MarkOpened remembers that the project at path was opened.
func (s *RepoService) MarkOpened(path string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.MarkOpened(path)
}

// SetTagBatch puts the label on the projects at the paths, or takes it off
// them. A label that a rule put on is turned off by remembering it, the
// same way it is for one project.
func (s *RepoService) SetTagBatch(paths []string, tag string, on bool) error {
	if err := s.setup(); err != nil {
		return err
	}
	tag = trimSpace(tag)
	if tag == "" {
		return errEmptyTagName
	}
	for _, path := range paths {
		project, ok := s.projectAt(path)
		if !ok {
			project = model.Project{Path: path}
		}
		tags := s.tagsFor(project)
		manual := tags.manual
		off := tags.off
		if on {
			off = removeString(off, tag)
			if !containsString(manual, tag) {
				manual = append(manual, tag)
			}
		} else {
			manual = removeString(manual, tag)
			if containsString(tags.auto, tag) && !containsString(off, tag) {
				off = append(off, tag)
			}
		}
		if err := s.store.SetProjectTags(path, manual, off); err != nil {
			return err
		}
	}
	return nil
}

// SetPinnedBatch keeps the projects at the paths at the top of the list, or
// takes them off the top.
func (s *RepoService) SetPinnedBatch(paths []string, pinned bool) error {
	if err := s.setup(); err != nil {
		return err
	}
	for _, path := range paths {
		if err := s.store.SetPinned(path, pinned); err != nil {
			return err
		}
	}
	return nil
}

// removeString takes the item out of the list.
func removeString(list []string, item string) []string {
	out := make([]string, 0, len(list))
	for _, value := range list {
		if value != item {
			out = append(out, value)
		}
	}
	return out
}
