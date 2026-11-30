/*
 * Copyright 2018-2019 Florent Biville (@fbiville)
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

// ParsedTemplate holds both sides of a parsed header template: the content to
// write in the source files and the regexp detecting the header written by the
// previous execution.
//
// Visible for testing.
type ParsedTemplate struct {
	ActualContent  string
	DetectionRegex *regexp.Regexp
}

// ParseTemplate renders the current header template, with the comment style
// applied and the reserved year parameters kept as placeholders for the second
// pass, and computes the regexp detecting the header written previously.
func ParseTemplate(versionedHeader *VersionedHeaderTemplate, style CommentStyle) (*ParsedTemplate, error) {
	currentData := injectReservedYearParameter(versionedHeader.Current.Data)
	commentedLines, err := ApplyComments(versionedHeader.Current.Lines, style)
	if err != nil {
		return nil, err
	}
	template, err := tpl.New("header").Parse(strings.Join(commentedLines, "\n"))
	if err != nil {
		return nil, err
	}
	builder := &strings.Builder{}
	err = template.Execute(builder, currentData)
	if err != nil {
		return nil, err
	}

	detectionRegex, err := regexp.Compile(ComputeHeaderDetectionRegex(versionedHeader.Previous.Lines))
	if err != nil {
		return nil, err
	}
	return &ParsedTemplate{
		ActualContent:  builder.String(),
		DetectionRegex: detectionRegex,
	}, nil
}

// injectReservedYearParameter returns a copy of data where the reserved year
// parameters are set to template placeholders. The template is then parsed a
// second time, file by file, with the actual year values.
func injectReservedYearParameter(data map[string]string) map[string]string {
	result := make(map[string]string, len(data)+4)
	for key, value := range data {
		result[key] = value
	}
	result["Year"] = "{{.YearRange}}" // deprecated but kept for backwards compatibility
	result["YearRange"] = "{{.YearRange}}"
	result["StartYear"] = "{{.StartYear}}"
	result["EndYear"] = "{{.EndYear}}"
	return result
}
