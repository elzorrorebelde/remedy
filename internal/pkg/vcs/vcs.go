/*
 * Copyright 2018-2020 Florent Biville (@fbiville)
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

package vcs

import (
	"fmt"
	"github.com/elzorrorebelde/remedy/internal/pkg/helper"
	"os/exec"
	"strings"
)

// Vcs is the subset of version control operations remedy needs.
type Vcs interface {
	// Status returns the output of the status command.
	Status(args ...string) (string, error)
	// Diff returns the output of the diff command.
	Diff(args ...string) (string, error)
	// LatestRevision returns the latest revision that touched file.
	LatestRevision(file string) (string, error)
	// Log returns the output of the log command.
	Log(args ...string) (string, error)
	// ShowContentAtRevision returns the content of path at revision.
	ShowContentAtRevision(path string, revision string) (string, error)
	// Root returns the absolute path of the repository root.
	Root() (string, error)
}

// Git implements Vcs with the git command-line tool.
type Git struct{}

// Status returns the output of "git status" with the given arguments.
func (*Git) Status(args ...string) (string, error) {
	return git(helper.PrependString("status", args)...)
}

// Diff returns the output of "git diff" with the given arguments.
func (*Git) Diff(args ...string) (string, error) {
	return git(helper.PrependString("diff", args)...)
}

// LatestRevision returns the hash of the latest commit that touched file.
func (g *Git) LatestRevision(file string) (string, error) {
	result, err := g.Log("-1", `--format=%H`, "--", file)
	if err != nil {
		return "", err
	}
	return strings.Trim(result, "\n"), nil
}

// Log returns the output of "git log" with the given arguments.
func (*Git) Log(args ...string) (string, error) {
	return git(helper.PrependString("log", args)...)
}

// ShowContentAtRevision returns the content of path at the given revision, or an
// empty string when the revision is empty.
func (*Git) ShowContentAtRevision(path string, revision string) (string, error) {
	if revision == "" {
		return "", nil
	}
	fullRevision, err := revParse(revision)
	if err != nil {
		return "", err
	}
	fullRevision = strings.Trim(fullRevision, "\n")
	return git("cat-file", "-p", fmt.Sprintf("%s:%s", fullRevision, path))
}

// Root returns the absolute path of the repository root.
func (*Git) Root() (string, error) {
	result, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return strings.Trim(result, "\n"), nil
}

// revParse returns the full hash of the given revision.
func revParse(revision string) (string, error) {
	return git("rev-parse", revision)
}

// git runs the git command with the given arguments and returns its standard
// output.
func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
