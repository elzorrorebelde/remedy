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

package fs

import (
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs"
	"github.com/mattn/go-zglob"
)

// PathMatcher selects the files remedy has to process.
type PathMatcher interface {
	// ScanAllFiles returns every file matching the inclusion patterns and not
	// matching the exclusion patterns.
	ScanAllFiles(includes []string, excludes []string, filesystem *FileSystem) ([]vcs.FileChange, error)
	// MatchFiles filters the given changes with the inclusion and exclusion
	// patterns.
	MatchFiles(changes []vcs.FileChange, includes []string, excludes []string, filesystem *FileSystem) []vcs.FileChange
}

type ZglobPathMatcher struct{}

// ScanAllFiles returns every local file matching the inclusion patterns and not
// matching the exclusion patterns.
func (*ZglobPathMatcher) ScanAllFiles(includes []string, excludes []string, filesystem *FileSystem) ([]vcs.FileChange, error) {
	result := make([]vcs.FileChange, 0)
	for _, includePattern := range includes {
		matches, err := zglob.Glob(includePattern)
		if err != nil {
			return nil, err
		}
		for _, matchedPath := range matches {
			if !isExcluded(matchedPath, excludes, filesystem) {
				result = append(result, vcs.FileChange{
					Path: matchedPath,
				})
			}
		}

	}
	return result, nil
}

// MatchFiles filters the given changes with the inclusion and exclusion
// patterns.
func (*ZglobPathMatcher) MatchFiles(changes []vcs.FileChange, includes []string, excludes []string, filesystem *FileSystem) []vcs.FileChange {
	result := make([]vcs.FileChange, 0)
	for _, change := range changes {
		if matches(change.Path, includes, excludes, filesystem) {
			result = append(result, change)
		}
	}
	return result
}

// matches reports whether path is included and not excluded.
func matches(path string, includes []string, excludes []string, filesystem *FileSystem) bool {
	return matchesPattern(path, includes) && !isExcluded(path, excludes, filesystem)
}

// isExcluded reports whether path is missing or matches one of the exclusion
// patterns.
func isExcluded(path string, excludes []string, filesystem *FileSystem) bool {
	return !filesystem.IsFile(path) || matchesPattern(path, excludes)
}

// matchesPattern reports whether path matches any of the given glob patterns.
func matchesPattern(path string, patterns []string) bool {
	for _, pattern := range patterns {
		if matched, err := zglob.Match(pattern, path); err == nil && matched {
			return true
		}
	}
	return false
}
