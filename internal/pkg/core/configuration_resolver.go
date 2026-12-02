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
	"log"
	"regexp"
	tpl "text/template"

	"github.com/elzorrorebelde/remedy/internal/pkg/fs"
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs"
)

type Configuration struct {
	HeaderFile   string      `json:"headerFile"`
	CommentStyle string      `json:"style"`
	Includes     []string    `json:"includes"`
	Excludes     []string    `json:"excludes,omitempty"`
	Owners       []Owner     `json:"owners"`
	TemplateData []OwnerData `json:"data,omitempty"`
	Path         *string
}

// Owner is an author declared in the configuration: the identifier is printed in
// the header, the emails identify its commits and since delimits when its
// property over the project started.
type Owner struct {
	Identifier string   `json:"identifier"`
	Emails     []string `json:"emails"`
	Since      string   `json:"since"`
}

// OwnerData is an owner contribution already resolved for a given file.
type OwnerData struct {
	Owner     string   `json:"owner"`
	Emails    []string `json:"emails"`
	YearStart string   `json:"yearStart"`
	YearEnd   string   `json:"yearEnd"`
}

// YearRange returns the copyright years of the owner: a single year when both
// bounds are equal, a range otherwise.
func (o OwnerData) YearRange() string {
	if o.YearStart == "" {
		return o.YearEnd
	}
	if o.YearEnd == "" || o.YearStart == o.YearEnd {
		return o.YearStart
	}
	return o.YearStart + "-" + o.YearEnd
}

// HeaderData is the data the header template is rendered with.
type HeaderData struct {
	Owners    []OwnerData
	YearRange string
	StartYear string
	EndYear   string
}

// ChangeSet describes the run: the compiled header template, the regexp
// detecting the header written previously and the files to update.
type ChangeSet struct {
	Template       *tpl.Template
	HeaderContents string
	HeaderRegex    *regexp.Regexp
	Owners         []Owner
	Windows        []vcs.Window
	Files          []vcs.FileChange
}

type ConfigurationResolver struct {
	Environment      *Environment
	ExecutionTracker ExecutionTracker
	PathMatcher      fs.PathMatcher
}

// ResolveEagerly parses the current and previous header templates, selects the
// files to process and returns the change set describing the run.
func (resolver *ConfigurationResolver) ResolveEagerly(currentConfig *Configuration) (*ChangeSet, error) {
	versionedTemplate, err := resolver.ExecutionTracker.RetrieveVersionedTemplate(currentConfig)
	if err != nil {
		return nil, err
	}

	parsedTemplate, err := ParseTemplate(versionedTemplate, ParseCommentStyle(currentConfig.CommentStyle))
	if err != nil {
		return nil, err
	}

	windows, err := resolver.ownerWindows(currentConfig)
	if err != nil {
		return nil, err
	}

	resolver.warnUnmatchedOwners(currentConfig.Owners)

	changes, err := resolver.getAffectedFiles(currentConfig, versionedTemplate)
	if err != nil {
		return nil, err
	}

	return &ChangeSet{
		Template:    parsedTemplate.Template,
		HeaderRegex: parsedTemplate.DetectionRegex,
		Owners:      currentConfig.Owners,
		Windows:     windows,
		Files:       changes,
	}, nil
}

// warnUnmatchedOwners warns about owners that match no contribution in the
// repository history, which is either a typo or an identity that has not
// committed yet. It never fails the run.
func (resolver *ConfigurationResolver) warnUnmatchedOwners(owners []Owner) {
	if len(owners) == 0 {
		return
	}
	versioningClient := resolver.Environment.VersioningClient
	emails, err := versioningClient.AuthorEmails()
	if err != nil {
		log.Printf("remedy warning, cannot list the commit authors\n\t%v", err)
		return
	}
	for _, unmatched := range UnmatchedEmails(owners, emails) {
		log.Printf("remedy warning, %s is not the author of any commit: check the spelling of that email", unmatched)
	}
	authors, err := versioningClient.AuthorNames()
	if err != nil {
		log.Printf("remedy warning, cannot list the commit author names\n\t%v", err)
		return
	}
	for _, identifier := range UnmatchedOwners(owners, emails, authors) {
		log.Printf("remedy warning, %q matches neither the emails nor the names of the commit authors", identifier)
	}
}

// ownerWindows resolves when each owner's property over the project started. A
// window that cannot be resolved disables window filtering instead of failing the
// run.
func (resolver *ConfigurationResolver) ownerWindows(config *Configuration) ([]vcs.Window, error) {
	if len(config.Owners) == 0 {
		return nil, nil
	}
	since := make([]string, len(config.Owners))
	for index, owner := range config.Owners {
		since[index] = owner.Since
	}
	windows, err := resolver.Environment.VersioningClient.OwnerWindows(since)
	if err != nil {
		log.Printf("remedy warning, cannot resolve the property windows of the owners, ignoring them\n\t%v", err)
		return nil, nil
	}
	return windows, nil
}

// getAffectedFiles returns the files to process: a full scan when the previous
// execution cannot be trusted, the files changed since its revision otherwise.
//
// When only the declared owners changed, the scan starts at the oldest affected
// property window instead: an owner inserted in the middle of the list shortens
// the window of the previous ones, which reattributes commits of files the new
// owner never touched.
func (resolver *ConfigurationResolver) getAffectedFiles(config *Configuration, versionedTemplate *VersionedHeaderTemplate) ([]vcs.FileChange, error) {
	versioningClient := resolver.Environment.VersioningClient
	fileSystem := resolver.Environment.FileSystem
	var (
		changes []vcs.FileChange
		err     error
	)

	revision := versionedTemplate.Revision
	if !versionedTemplate.RequiresFullScan() && versionedTemplate.OwnersChanged() {
		if oldestRevision, ok := resolver.oldestOwnerRevision(config, versionedTemplate); ok {
			revision = oldestRevision
		} else {
			log.Print("Unable to resolve the oldest affected owner revision, triggering a full scan")
			revision = ""
		}
	}

	if versionedTemplate.RequiresFullScan() || revision == "" {
		if versionedTemplate.Revision == "" {
			log.Print("Unable to get last execution revision, triggering a full scan")
		} else {
			log.Printf("Configuration and/or license header template changed since last execution (%s), triggering a full scan", versionedTemplate.Revision)
		}
		changes, err = resolver.PathMatcher.ScanAllFiles(config.Includes, config.Excludes, fileSystem)
		if err != nil {
			return nil, err
		}
	} else {
		log.Printf("Scanning changes since revision %s", revision)
		fileChanges, err := versioningClient.GetChanges(revision)
		if err != nil {
			return nil, err
		}
		changes = resolver.PathMatcher.MatchFiles(fileChanges, config.Includes, config.Excludes, fileSystem)
	}
	return versioningClient.AddMetadata(changes, resolver.Environment.Clock)
}

// oldestOwnerRevision returns the revision whose commit date is the oldest among
// the current and previous owners, that is, the point of the history from which
// the headers may need to be recomputed.
func (resolver *ConfigurationResolver) oldestOwnerRevision(config *Configuration, versionedTemplate *VersionedHeaderTemplate) (string, bool) {
	revisions := make([]string, 0, len(config.Owners))
	seen := make(map[string]struct{})
	for _, owners := range [][]Owner{config.Owners, versionedTemplate.Previous.Owners} {
		for _, owner := range owners {
			if owner.Since == "" {
				return "", false
			}
			if _, ok := seen[owner.Since]; ok {
				continue
			}
			seen[owner.Since] = struct{}{}
			revisions = append(revisions, owner.Since)
		}
	}
	if len(revisions) == 0 {
		return "", false
	}

	windows, err := resolver.Environment.VersioningClient.OwnerWindows(revisions)
	if err != nil {
		log.Printf("remedy warning, cannot resolve the owner property windows\n\t%v", err)
		return "", false
	}
	oldest := 0
	for index := range windows {
		if windows[index].Since < windows[oldest].Since {
			oldest = index
		}
	}
	return revisions[oldest], true
}
