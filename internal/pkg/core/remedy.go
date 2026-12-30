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

package core

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/elzorrorebelde/remedy/internal/pkg/fs"
	"github.com/elzorrorebelde/remedy/internal/pkg/helper"
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs"
)

type Remedy struct {
	Fs    *fs.FileSystem
	Clock helper.Clock
}

// Run updates the header of every file listed in the change set.
func (remedy *Remedy) Run(config *ChangeSet) {
	for _, file := range config.Files {
		remedy.UpdateFile(file, config)
	}
}

// UpdateFile replaces the detected header of the given file with the rendered
// one, keeping the start year it already declared when that year is earlier than
// the first commit of the file.
func (remedy *Remedy) UpdateFile(change vcs.FileChange, config *ChangeSet) {
	path := change.Path
	originalContents, err := remedy.Fs.FileReader.Read(path)
	if err != nil {
		log.Fatalf("remedy execution error, cannot read file %s\n\t%v", path, err)
	}

	fileContents := string(originalContents)
	matchLocation := config.HeaderRegex.FindStringIndex(fileContents)
	existingHeader := ""
	if matchLocation != nil {
		existingHeader = fileContents[matchLocation[0]:matchLocation[1]]
		fileContents = strings.TrimLeft(fileContents[:matchLocation[0]]+fileContents[matchLocation[1]:], "\n")
	}

	finalHeaderContent, err := remedy.renderHeader(change, config, existingHeader)
	if err != nil {
		log.Fatalf("remedy execution error, cannot parse header for file %s\n\t%v", path, err)
	}
	newContents := append([]byte(fmt.Sprintf("%s%s", finalHeaderContent, "\n\n")), []byte(fileContents)...)
	if bytes.Equal(originalContents, newContents) {
		return
	}
	remedy.writeToFile(path, newContents)
}

// renderHeader renders the header template of the given file, with one copyright
// line per owner that has commits in it.
func (remedy *Remedy) renderHeader(change vcs.FileChange, config *ChangeSet, existingHeader string) (string, error) {
	owners, attribution := ComputeOwnerSpans(change, config.Owners, config.Windows, existingHeader, remedy.clock())
	if attribution.Degraded {
		log.Printf("remedy warning, copyright years of %s computed by %s: declare the commit emails of its owners to avoid guessing", change.Path, attribution.Reason)
	}

	startYear, endYear, err := ComputeCopyrightYears(&change, existingHeader)
	if err != nil {
		return "", err
	}

	builder := &strings.Builder{}
	data := HeaderData{
		Owners:    owners,
		StartYear: strconv.Itoa(startYear),
		EndYear:   strconv.Itoa(endYear),
		YearRange: collapsedYearRange(startYear, endYear),
	}
	if err := config.Template.Execute(builder, data); err != nil {
		return "", err
	}
	return strings.TrimRight(trimTrailingWhitespace(builder.String()), "\n\r"), nil
}

// clock returns the clock to date unversioned files with.
func (remedy *Remedy) clock() helper.Clock {
	if remedy.Clock == nil {
		return helper.SystemClock{}
	}
	return remedy.Clock
}

// collapsedYearRange returns a single year when both bounds are the same, a year
// range otherwise.
//
// Visible for testing.
func collapsedYearRange(startYear int, endYear int) string {
	if startYear == endYear {
		return strconv.Itoa(startYear)
	}
	return fmt.Sprintf("%d-%d", startYear, endYear)
}

// ComputeCopyrightYears returns the copyright year range of a file. A start year
// found in its existing header wins over the first commit year when it is
// earlier, since the claim may predate the versioning history.
//
// Visible for testing.
func ComputeCopyrightYears(change *vcs.FileChange, existingHeader string) (int, int, error) {
	regex := regexp.MustCompile(`(\d{4})(?:\s*-\s*(\d{4}))?`)
	matches := regex.FindStringSubmatch(existingHeader)
	creationYear := change.CreationYear
	if len(matches) > 2 {
		startYearInHeader, err := strconv.Atoi(matches[1])
		if err != nil {
			return 0, 0, err
		}
		if startYearInHeader < creationYear {
			creationYear = startYearInHeader
		}
	}
	lastEditionYear := change.LastEditionYear
	if lastEditionYear != 0 && lastEditionYear != creationYear {
		return creationYear, lastEditionYear, nil
	}
	return creationYear, creationYear, nil
}

// writeToFile truncates the file and writes the new contents.
func (remedy *Remedy) writeToFile(path string, newContents []byte) {
	file, err := remedy.Fs.FileWriter.Open(path, os.O_WRONLY|os.O_TRUNC, os.ModeAppend)
	if err != nil {
		log.Fatalf("remedy execution error, cannot open file %s\n\t%v", path, err)
	}
	defer fs.UnsafeClose(file)
	err = file.Write(newContents)
	if err != nil {
		log.Fatalf("remedy execution error, cannot write to file %s\n\t%v", path, err)
	}
}
