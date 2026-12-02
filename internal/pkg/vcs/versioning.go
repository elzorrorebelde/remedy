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
	"strconv"
	"strings"
	"time"
)

// VersioningClient tells which files changed and when they were created and last
// edited.
type VersioningClient interface {
	// GetChanges returns the files changed since revision, committed or not.
	GetChanges(revision string) ([]FileChange, error)
	// AddMetadata fills the creation and last edition years of every change from
	// the file history.
	AddMetadata(changes []FileChange, clock helper.Clock) ([]FileChange, error)
	// OwnerWindows returns one property window per given revision, in order.
	OwnerWindows(since []string) ([]Window, error)
	// AuthorEmails returns the distinct author emails of the repository history.
	AuthorEmails() ([]string, error)
	// AuthorNames returns the distinct author names of the repository history.
	AuthorNames() ([]string, error)
	// GetClient returns the underlying version control client.
	GetClient() Vcs
}

type Client struct {
	Vcs Vcs
}

// Commit is a commit that touched a file, with its timestamp and the identity of
// its author.
type Commit struct {
	Timestamp int64
	Email     string
	Author    string
}

// Year returns the year of the commit timestamp, in UTC so that the result does
// not depend on the local time zone.
func (c Commit) Year() int {
	return time.Unix(c.Timestamp, 0).UTC().Year()
}

// Window is the slice of the repository history in which an owner has had
// property of the project: from Since (included) until Until (excluded). An
// Until of zero means the window is open-ended.
type Window struct {
	Since int64
	Until int64
}

type FileChange struct {
	Path            string
	CreationYear    int
	LastEditionYear int
	Commits         []Commit
}

type FileHistory struct {
	CreationYear    int
	LastEditionYear int
	Commits         []Commit
}

const (
	duplicatedRenamedContents = "R100"
	duplicatedCopiedContents  = "C100"
)

// GetChanges returns the files changed since revision, committed or not.
func (client *Client) GetChanges(revision string) ([]FileChange, error) {
	vcs := client.Vcs
	committedChanges, err := GetCommittedChanges(vcs, revision)
	if err != nil {
		return nil, err
	}
	uncommittedChanges, err := GetUncommittedChanges(vcs)
	if err != nil {
		return nil, err
	}
	return merge(committedChanges, uncommittedChanges), nil
}

// AddMetadata fills the creation and last edition years of every change from the
// file history.
func (client *Client) AddMetadata(changes []FileChange, clock helper.Clock) ([]FileChange, error) {
	for i, change := range changes {
		history, err := GetFileHistory(client.Vcs, change.Path, clock)
		if err != nil {
			return nil, err
		}
		change.CreationYear = history.CreationYear
		change.LastEditionYear = history.LastEditionYear
		change.Commits = history.Commits
		changes[i] = change
	}
	return changes, nil
}

// OwnerWindows resolves the commit date that opens each owner's property window.
// Every window ends where the next one opens and the last one is open-ended.
func (client *Client) OwnerWindows(since []string) ([]Window, error) {
	result := make([]Window, len(since))
	for i, revision := range since {
		date, err := client.commitDate(revision)
		if err != nil {
			return nil, err
		}
		result[i] = Window{Since: date}
		if i > 0 {
			result[i-1].Until = date
		}
	}
	return result, nil
}

// AuthorEmails returns the distinct author emails of the repository history.
func (client *Client) AuthorEmails() ([]string, error) {
	return client.authors("--format=%ae")
}

// AuthorNames returns the distinct author names of the repository history.
func (client *Client) AuthorNames() ([]string, error) {
	return client.authors("--format=%an")
}

// authors returns the distinct values of format in the repository history.
func (client *Client) authors(format string) ([]string, error) {
	output, err := client.Vcs.Log(format)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	result := make([]string, 0)
	for _, line := range strings.Split(output, "\n") {
		value := strings.TrimSpace(line)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result, nil
}

// commitDate returns the unix timestamp of the given revision.
func (client *Client) commitDate(revision string) (int64, error) {
	output, err := client.Vcs.Log("-1", "--format=%at", revision)
	if err != nil {
		return 0, err
	}
	date, err := strconv.ParseInt(strings.TrimSpace(output), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("cannot parse commit date of revision %q: %w", revision, err)
	}
	return date, nil
}

// GetClient returns the underlying version control client.
func (client *Client) GetClient() Vcs {
	return client.Vcs
}

// GetCommittedChanges returns the files changed between revision and HEAD,
// skipping deletions and following renames.
func GetCommittedChanges(vcs Vcs, revision string) ([]FileChange, error) {
	revisions := fmt.Sprintf("%s..HEAD", revision)
	output, err := vcs.Diff("--name-status", revisions)
	if err != nil {
		return nil, err
	}
	result := make([]FileChange, 0)
	for _, line := range strings.Split(output, "\n") {
		if line == "" {
			continue
		}
		statusName := strings.SplitN(line, "\t", 2)
		status := strings.Trim(statusName[0], " ")
		switch {
		case status == "D":
			// ignore
		case strings.HasPrefix(status, "R"):
			statusName := strings.SplitN(line, "\t", 3)
			result = append(result, FileChange{
				Path: strings.Trim(statusName[2], " "),
			})
		default:
			result = append(result, FileChange{
				Path: strings.Trim(statusName[1], " "),
			})
		}
	}
	return result, nil
}

// GetUncommittedChanges returns the files reported by the version control
// status, skipping deletions.
func GetUncommittedChanges(vcs Vcs) ([]FileChange, error) {
	output, err := vcs.Status("--porcelain")
	if err != nil {
		return nil, err
	}
	result := make([]FileChange, 0)
	if output == "" {
		return result, nil
	}
	for _, line := range strings.Split(output, "\n") {
		if line == "" {
			continue
		}
		statusName := strings.SplitN(strings.Trim(line, " "), " ", 2)
		statuses := strings.Trim(statusName[0], " ")
		if strings.Contains(statuses, "D") {
			continue
		}
		result = append(result, FileChange{
			Path: strings.Trim(statusName[1], " "),
		})
	}
	return result, nil
}

// GetFileHistory returns the creation and last edition years of file according
// to its commit history, defaulting both to the current year.
func GetFileHistory(vcs Vcs, file string, clock helper.Clock) (*FileHistory, error) {
	output, err := vcs.Log("--follow", "--name-status", "--format=%at %ae %an", "--", file)
	if err != nil {
		return nil, err
	}
	commits, err := getCommits(file, output)
	if err != nil {
		return nil, err
	}
	defaultYear := clock.Now().Year()
	history := FileHistory{
		CreationYear:    defaultYear,
		LastEditionYear: defaultYear,
		Commits:         commits,
	}

	if len(commits) > 0 {
		history.CreationYear = commits[0].Year()
		history.LastEditionYear = commits[0].Year()
		for _, commit := range commits {
			if commit.Year() < history.CreationYear {
				history.CreationYear = commit.Year()
			}
			if commit.Year() > history.LastEditionYear {
				history.LastEditionYear = commit.Year()
			}
		}
	}

	return &history, nil
}

// getCommits extracts the commits of file from a "--format=%at %ae %an
// --name-status" log output, skipping the commits which only renamed or copied
// the file.
func getCommits(file string, log string) ([]Commit, error) {
	var result []Commit
	lines := strings.Split(strings.ReplaceAll(log, "\n\n", "\n"), "\n")
	if len(lines) > 0 {
		lines = lines[0 : len(lines)-1]
	}
	for i := 1; i < len(lines); i += 2 {
		line := lines[i]
		nameStatus := strings.Split(line, "\t")[0]
		if nameStatus == duplicatedRenamedContents || nameStatus == duplicatedCopiedContents {
			continue
		}
		commit, err := parseCommit(lines[i-1])
		if err != nil {
			errorMsg := "could not parse timestamp (line %d) of file %q history. Full commit log below%s%s"
			return nil, fmt.Errorf(errorMsg, i, file, "\n", log)
		}
		result = append(result, commit)
	}
	return result, nil
}

// parseCommit parses a "timestamp email author" log header line.
func parseCommit(line string) (Commit, error) {
	fields := strings.SplitN(strings.TrimSpace(line), " ", 3)
	timestamp, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return Commit{}, err
	}
	commit := Commit{Timestamp: timestamp}
	if len(fields) > 1 {
		commit.Email = strings.TrimSpace(fields[1])
	}
	if len(fields) > 2 {
		commit.Author = strings.TrimSpace(fields[2])
	}
	return commit, nil
}

// merge returns the union of both change lists, without duplicates. Changes are
// identified by path.
func merge(changes []FileChange, changes2 []FileChange) []FileChange {
	result := make([]FileChange, 0, len(changes)+len(changes2))
	seen := make(map[string]struct{}, len(changes)+len(changes2))
	for _, change := range append(append([]FileChange{}, changes...), changes2...) {
		if _, ok := seen[change.Path]; ok {
			continue
		}
		seen[change.Path] = struct{}{}
		result = append(result, change)
	}
	return result
}
