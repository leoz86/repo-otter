package app

import (
	"github.com/qiawen/repo-otter/internal/gitx"
	"github.com/qiawen/repo-otter/internal/model"
)

// History returns the history of the project at path, of the branch given,
// or of the branch that is checked out. The commits that are only on this
// machine are told apart from the ones the remote has.
func (s *RepoService) History(path string, branch string, limit int) (model.GitLog, error) {
	return gitx.History(path, branch, limit)
}
