/*
 * Copyright 2020 Florent Biville (@fbiville)
 * Copyright 2026 Jorge Javier Araya Navarro
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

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
