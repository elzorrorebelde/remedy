/*
 * Copyright 2018-2026 Florent Biville (@fbiville), Jorge Javier Araya Navarro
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
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/elzorrorebelde/remedy/internal/pkg/helper"
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs"
)

// Attribution criteria, from the most to the least precise.
const (
	// AttributionByEmail means every commit was attributed by author email.
	AttributionByEmail = "email"
	// AttributionByName means some commits were attributed by author name because
	// none of the owner's emails matched.
	AttributionByName = "name"
	// AttributionByWindow means some commits were attributed by their date only.
	AttributionByWindow = "window"
	// AttributionByHistory means the file has no commit history at all.
	AttributionByHistory = "history"
)

// Attribution tells how the owners of a file were resolved, so that callers can
// warn about the imprecise cases.
type Attribution struct {
	// Degraded reports whether any commit could not be attributed by email.
	Degraded bool
	// Reason is the weakest criterion used to attribute commits.
	Reason string
}

// ComputeOwnerSpans returns one entry per owner that has commits in the file,
// with the years those commits span. Owners without commits are omitted: they
// do not hold any copyright on the file.
//
// Visible for testing.
func ComputeOwnerSpans(change vcs.FileChange, owners []Owner, windows []vcs.Window, existingHeader string, clock helper.Clock) ([]OwnerData, Attribution) {
	attribution := Attribution{Reason: AttributionByEmail}
	if len(owners) == 0 {
		return nil, attribution
	}

	years := make([][]int, len(owners))
	unclaimed := make([]vcs.Commit, 0, len(change.Commits))
	for _, commit := range change.Commits {
		index := ownerByEmail(owners, commit.Email)
		if index < 0 {
			index = ownerByName(owners, commit.Author)
			if index >= 0 {
				attribution.Degraded = true
				attribution.Reason = weakest(attribution.Reason, AttributionByName)
			}
		}
		if index >= 0 && inWindow(windows, index, commit) {
			years[index] = append(years[index], commit.Year())
			continue
		}
		unclaimed = append(unclaimed, commit)
	}

	for _, commit := range unclaimed {
		if !declaresNoEmails(owners) {
			// The owners do declare their commit emails, so a commit whose author
			// matches none of them belongs to somebody else.
			continue
		}
		index := ownerByWindow(windows, commit)
		if index < 0 {
			continue
		}
		years[index] = append(years[index], commit.Year())
		attribution.Degraded = true
		attribution.Reason = weakest(attribution.Reason, AttributionByWindow)
	}

	if len(change.Commits) == 0 {
		start, end := change.CreationYear, change.LastEditionYear
		currentYear := clock.Now().Year()
		if start == 0 {
			start = currentYear
		}
		if end == 0 {
			end = currentYear
		}
		years[0] = append(years[0], start, end)
		attribution.Degraded = true
		attribution.Reason = weakest(attribution.Reason, AttributionByHistory)
	}

	result := make([]OwnerData, 0, len(owners))
	for index, owner := range owners {
		if len(years[index]) == 0 {
			continue
		}
		start, end := minMax(years[index])
		if len(result) == 0 {
			if claimed, ok := claimedStartYear(existingHeader); ok && claimed < start {
				start = claimed
			}
		}
		result = append(result, OwnerData{
			Owner:     owner.Identifier,
			Emails:    owner.Emails,
			YearStart: strconv.Itoa(start),
			YearEnd:   strconv.Itoa(end),
		})
	}
	return result, attribution
}

// UnmatchedEmails returns the owner emails that never appear in the given
// repository emails, so that typos and unused identities can be warned about.
//
// Visible for testing.
func UnmatchedEmails(owners []Owner, repositoryEmails []string) []string {
	known := make(map[string]struct{}, len(repositoryEmails))
	for _, email := range repositoryEmails {
		known[strings.ToLower(strings.TrimSpace(email))] = struct{}{}
	}
	result := make([]string, 0)
	for _, owner := range owners {
		for _, email := range owner.Emails {
			if _, ok := known[strings.ToLower(strings.TrimSpace(email))]; ok {
				continue
			}
			result = append(result, fmt.Sprintf("%s (%s)", owner.Identifier, email))
		}
	}
	return result
}

// UnmatchedOwners returns the identifiers of the owners that match no repository
// author, neither by email nor by name.
//
// Visible for testing.
func UnmatchedOwners(owners []Owner, repositoryEmails []string, repositoryAuthors []string) []string {
	emails := make(map[string]struct{}, len(repositoryEmails))
	for _, email := range repositoryEmails {
		emails[strings.ToLower(strings.TrimSpace(email))] = struct{}{}
	}
	authors := make(map[string]struct{}, len(repositoryAuthors))
	for _, author := range repositoryAuthors {
		authors[strings.ToLower(strings.TrimSpace(author))] = struct{}{}
	}
	result := make([]string, 0)
	for _, owner := range owners {
		matched := false
		for _, email := range owner.Emails {
			if _, ok := emails[strings.ToLower(strings.TrimSpace(email))]; ok {
				matched = true
				break
			}
		}
		if !matched {
			_, matched = authors[strings.ToLower(strings.TrimSpace(NormalizeIdentifier(owner.Identifier)))]
		}
		if !matched {
			result = append(result, owner.Identifier)
		}
	}
	return result
}

// declaresNoEmails reports whether no owner declares commit emails, which means
// the property windows are the only attribution criterion available.
func declaresNoEmails(owners []Owner) bool {
	for _, owner := range owners {
		for _, email := range owner.Emails {
			if strings.TrimSpace(email) != "" {
				return false
			}
		}
	}
	return true
}

// ownerByEmail returns the index of the owner whose emails contain email, or -1.
func ownerByEmail(owners []Owner, email string) int {
	if email == "" {
		return -1
	}
	for index, owner := range owners {
		for _, candidate := range owner.Emails {
			if equalFoldTrim(candidate, email) {
				return index
			}
		}
	}
	return -1
}

// ownerByName returns the index of the owner whose normalized identifier matches
// author, or -1.
func ownerByName(owners []Owner, author string) int {
	if author == "" {
		return -1
	}
	for index, owner := range owners {
		if equalFoldTrim(NormalizeIdentifier(owner.Identifier), author) {
			return index
		}
	}
	return -1
}

// inWindow reports whether commit belongs to the property window of the owner at
// index. A missing window means the owner holds property over the whole history.
func inWindow(windows []vcs.Window, index int, commit vcs.Commit) bool {
	if index >= len(windows) {
		return true
	}
	window := windows[index]
	if window.Since != 0 && commit.Timestamp < window.Since {
		return false
	}
	if window.Until != 0 && commit.Timestamp >= window.Until {
		return false
	}
	return true
}

// ownerByWindow returns the index of the owner holding property when commit was
// authored, or -1.
func ownerByWindow(windows []vcs.Window, commit vcs.Commit) int {
	for index := range windows {
		if inWindow(windows, index, commit) {
			return index
		}
	}
	return -1
}

// claimedStartYear returns the first copyright year claimed by the given header.
func claimedStartYear(header string) (int, bool) {
	matches := copyrightYearPattern.FindStringSubmatch(header)
	if len(matches) < 2 {
		return 0, false
	}
	year, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, false
	}
	return year, true
}

// minMax returns the lowest and highest values of years.
func minMax(years []int) (int, int) {
	min, max := years[0], years[0]
	for _, year := range years {
		if year < min {
			min = year
		}
		if year > max {
			max = year
		}
	}
	return min, max
}

// copyrightYearPattern matches a copyright year or year range.
var copyrightYearPattern = regexp.MustCompile(`(\d{4})(?:\s*-\s*(\d{4}))?`)

// NormalizeIdentifier removes the trailing parenthesized handle of an identifier,
// for example "Florent Biville (@fbiville)" becomes "Florent Biville".
//
// Visible for testing.
func NormalizeIdentifier(identifier string) string {
	trimmed := strings.TrimSpace(identifier)
	if !strings.HasSuffix(trimmed, ")") {
		return trimmed
	}
	opening := strings.LastIndex(trimmed, "(")
	if opening <= 0 {
		return trimmed
	}
	return strings.TrimSpace(trimmed[:opening])
}

// equalFoldTrim reports whether both values are the same ignoring surrounding
// spaces and case.
func equalFoldTrim(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// weakest returns the least precise of both attribution criteria.
func weakest(current string, candidate string) string {
	if precision(current) <= precision(candidate) {
		return current
	}
	return candidate
}

// precision ranks the attribution criteria: the higher, the more precise.
func precision(criterion string) int {
	switch criterion {
	case AttributionByEmail:
		return 4
	case AttributionByName:
		return 3
	case AttributionByWindow:
		return 2
	default:
		return 1
	}
}
