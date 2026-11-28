// RepoOtter scans the directories the user points it at, finds the
// projects in them, and tells what each one is made of: its name, how much
// space it takes, which technologies it uses, what its README says, and the
// labels the user puts on it.
//
// Everything is read from the files on disk. No project is sent anywhere,
// and no service is asked what a technology stack is.
//
// The work is done by the packages under internal: the projects are found
// and measured by internal/project, the repositories are read by
// internal/gitx, the space is worked out by internal/space, and everything
// is kept by internal/store. The service the frontend calls lives in
// internal/app.
package main

import (
	"github.com/qiawen/repo-otter/internal/app"
)

func main() {
	app.Run()
}
