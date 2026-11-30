package core

import (
	"github.com/elzorrorebelde/remedy/internal/pkg/fs"
	"github.com/elzorrorebelde/remedy/internal/pkg/helper"
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs"
)

// DefaultEnvironment returns the production dependencies: git, the OS
// filesystem, the system clock and the published JSON schema.
func DefaultEnvironment() *Environment {
	return &Environment{
		VersioningClient: &vcs.Client{
			Vcs: &vcs.Git{},
		},
		FileSystem:     fs.DefaultFileSystem(),
		Clock:          helper.SystemClock{},
		SchemaLocation: "https://raw.githubusercontent.com/elzorrorebelde/remedy/master/docs/schema.json",
	}
}

// Environment holds the dependencies remedy relies on.
type Environment struct {
	VersioningClient vcs.VersioningClient
	FileSystem       *fs.FileSystem
	Clock            helper.Clock
	SchemaLocation   string
}
