/*
 * Copyright 2018-2019 Florent Biville (@fbiville)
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
	"regexp"
	"strings"
	tpl "text/template"
)

// templateHole is the placeholder used to render the previous header template
// with every dynamic value turned into a hole, so that the detection regexp
// tolerates any author name and any copyright years.
const (
	ownerHole     = "{{.Owner}}"
	firstYearHole = "{{.StartYear}}"
	lastYearHole  = "{{.EndYear}}"
	yearRangeHole = "{{.YearRange}}"
)

// ParsedTemplate holds the compiled header template and the regexp detecting the
// header written by the previous execution.
//
// Visible for testing.
type ParsedTemplate struct {
	Template       *tpl.Template
	DetectionRegex *regexp.Regexp
}

// ParseTemplate compiles the current header template, with the comment style
// applied, and computes the regexp detecting the header written previously.
func ParseTemplate(versionedHeader *VersionedHeaderTemplate, style CommentStyle) (*ParsedTemplate, error) {
	commentedLines, err := ApplyComments(versionedHeader.Current.Lines, style)
	if err != nil {
		return nil, err
	}
	headerTemplate, err := tpl.New("header").Option("missingkey=error").Parse(strings.Join(commentedLines, "\n"))
	if err != nil {
		return nil, err
	}

	previousLines, from, to, err := detectionLines(versionedHeader.Previous)
	if err != nil {
		return nil, err
	}
	detectionRegex, err := regexp.Compile(ComputeHeaderDetectionRegexWithLoop(previousLines, from, to))
	if err != nil {
		return nil, err
	}

	return &ParsedTemplate{
		Template:       headerTemplate,
		DetectionRegex: detectionRegex,
	}, nil
}

// detectionLines returns the header lines the detection regexp is built from,
// along with the half-open range of lines that the owner loop may render any
// number of times. A negative range means the template has no owner loop.
//
// When the previous template loops over the owners, those lines are obtained by
// rendering it with a single owner and every dynamic value replaced by a hole.
// The rendered lines are then compared with the render without any owner, which
// tells which lines the loop contributes. Headers written without a loop are
// detected from their lines, as they always were.
func detectionLines(previous *HeaderTemplate) ([]string, int, int, error) {
	if previous == nil {
		return nil, -1, -1, nil
	}
	if !hasOwnerLoop(previous.Lines) {
		return trimTrailingWhitespaceLines(previous.Lines), -1, -1, nil
	}
	withoutOwners, err := renderPrevious(previous, 0)
	if err != nil {
		return nil, -1, -1, err
	}
	withOneOwner, err := renderPrevious(previous, 1)
	if err != nil {
		return nil, -1, -1, err
	}
	from, to := insertedLines(withoutOwners, withOneOwner)
	return withOneOwner, from, to, nil
}

// renderPrevious renders the previous header template with the given number of
// owners, every dynamic value being a hole.
func renderPrevious(previous *HeaderTemplate, owners int) ([]string, error) {
	previousTemplate, err := tpl.New("previous").Option("missingkey=error").Parse(strings.Join(previous.Lines, "\n"))
	if err != nil {
		return nil, err
	}
	builder := &strings.Builder{}
	if err := previousTemplate.Execute(builder, holeData(owners)); err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimRight(builder.String(), "\n\r"), "\n")
	return trimTrailingWhitespaceLines(lines), nil
}

// insertedLines returns the half-open range of lines that rendering one owner
// adds to the rendering without any owner, or a negative range when both
// renderings hold the same lines.
func insertedLines(without []string, withOne []string) (int, int) {
	prefix := 0
	for prefix < len(without) && prefix < len(withOne) && without[prefix] == withOne[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(without)-prefix && suffix < len(withOne)-prefix &&
		without[len(without)-1-suffix] == withOne[len(withOne)-1-suffix] {
		suffix++
	}
	from := prefix
	to := len(withOne) - suffix
	if to <= from {
		return -1, -1
	}
	return from, to
}

// hasOwnerLoop reports whether the given header lines loop over the owners.
func hasOwnerLoop(lines []string) bool {
	for _, line := range lines {
		if strings.Contains(line, "{{") && strings.Contains(line, "range ") {
			return true
		}
	}
	return false
}

// holeData returns the render data where every dynamic value is a hole.
//
// Both year bounds of an owner hold the year range hole: that way the rendered
// years are a single hole, with no literal hyphen that would make the detection
// regexp reject the single-year copyright lines.
func holeData(owners int) HeaderData {
	entries := make([]OwnerData, owners)
	for index := range entries {
		entries[index] = OwnerData{Owner: ownerHole, YearStart: yearRangeHole, YearEnd: yearRangeHole}
	}
	return HeaderData{
		Owners:    entries,
		YearRange: yearRangeHole,
		StartYear: firstYearHole,
		EndYear:   lastYearHole,
	}
}
