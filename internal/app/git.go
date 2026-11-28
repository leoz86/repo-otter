package app

import (
	"context"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/qiawen/repo-otter/internal/gitx"
	"github.com/qiawen/repo-otter/internal/model"
)

// StateProgress says how far the reading of the states has come.
type StateProgress struct {
	// ID tells the runs apart, so that the page ignores the progress of a
	// run it has already replaced.
	ID int64 `json:"id"`
	// Done and Total say how many projects were looked at.
	Done  int `json:"done"`
	Total int `json:"total"`
	// Current is the project being looked at.
	Current string `json:"current"`
}

// StateProgressEvent is sent while the states are read.
var StateProgressEvent = mygo.NewEvent[StateProgress]("stateProgress")

// stateMu guards the fields of the run that reads the states.
var (
	stateMu     sync.Mutex
	stateCancel context.CancelFunc
	stateID     int64
)

// RefreshStates works out the state of every project that was scanned, and
// hands each one to out as soon as it is ready. It runs on its own
// goroutine, and tells the page how far it has come.
func (s *RepoService) RefreshStates(ctx context.Context, out *mygo.Channel[model.ProjectState]) error {
	if err := s.setup(); err != nil {
		return err
	}
	// A run that starts replaces the one before it.
	stateMu.Lock()
	if stateCancel != nil {
		stateCancel()
	}
	ctx, cancel := context.WithCancel(ctx)
	stateCancel = cancel
	stateID++
	id := stateID
	stateMu.Unlock()
	defer cancel()

	projects := s.allCachedProjects()
	total := len(projects)
	// The states are written out every so many projects, for writing them
	// all at once at the end would lose everything when the run is stopped.
	const batch = 25
	pending := make([]model.ProjectState, 0, batch)
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		if err := s.store.SaveStates(pending); err != nil {
			return err
		}
		pending = pending[:0]
		return nil
	}
	for i, project := range projects {
		if ctx.Err() != nil {
			_ = flush()
			return nil
		}
		state := gitx.ComputeState(project.Path)
		state.CheckedAt = time.Now()
		s.reportState(id, StateProgress{
			Done:    i + 1,
			Total:   total,
			Current: project.Name,
		})
		pending = append(pending, state)
		if len(pending) >= batch {
			if err := flush(); err != nil {
				return err
			}
		}
		if err := out.Send(state); err != nil {
			_ = flush()
			return err
		}
	}
	return flush()
}

// CancelStates stops the run that reads the states.
func (s *RepoService) CancelStates() {
	stateMu.Lock()
	defer stateMu.Unlock()
	if stateCancel != nil {
		stateCancel()
		stateCancel = nil
	}
}

// reportState sends the progress of a run, unless that run was replaced.
func (s *RepoService) reportState(id int64, progress StateProgress) {
	stateMu.Lock()
	current := stateID
	stateMu.Unlock()
	if id != current {
		return
	}
	progress.ID = id
	StateProgressEvent.Broadcast(progress)
}

// States are the states that were worked out, by the path of the project.
func (s *RepoService) States() map[string]model.ProjectState {
	if err := s.setup(); err != nil {
		return map[string]model.ProjectState{}
	}
	return s.store.States()
}

// ProjectState works out the state of one project, and keeps it.
func (s *RepoService) ProjectState(path string) (model.ProjectState, error) {
	if err := s.setup(); err != nil {
		return model.ProjectState{}, err
	}
	state := gitx.ComputeState(path)
	state.CheckedAt = time.Now()
	if err := s.store.SaveState(state); err != nil {
		return state, err
	}
	return state, nil
}

// History returns the history of the project at path, of the branch given,
// or of the branch that is checked out. The commits that are only on this
// machine are told apart from the ones the remote has.
func (s *RepoService) History(path string, branch string, limit int) (model.GitLog, error) {
	return gitx.History(path, branch, limit)
}
