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

package core_test

import (
	"strings"
	tpl "text/template"

	"github.com/elzorrorebelde/remedy/internal/pkg/core"
	. "github.com/elzorrorebelde/remedy/internal/pkg/core"
	core_mocks "github.com/elzorrorebelde/remedy/internal/pkg/core_mocks"
	"github.com/elzorrorebelde/remedy/internal/pkg/fs"
	"github.com/elzorrorebelde/remedy/internal/pkg/fs_mocks"
	"github.com/elzorrorebelde/remedy/internal/pkg/helper_mocks"
	. "github.com/elzorrorebelde/remedy/internal/pkg/vcs"
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs_mocks"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("Configuration parser", func() {
	var (
		t                     GinkgoTInterface
		fileReader            *fs_mocks.FileReader
		fileWriter            *fs_mocks.FileWriter
		fileSystem            *fs.FileSystem
		versioningClient      *vcs_mocks.VersioningClient
		tracker               *core_mocks.ExecutionTracker
		pathMatcher           *fs_mocks.PathMatcher
		clock                 *helper_mocks.Clock
		initialChanges        []FileChange
		includes              []string
		excludes              []string
		resultingChanges      []FileChange
		systemConfiguration   *core.Environment
		owners                []core.Owner
		revision              string
		configurationResolver *core.ConfigurationResolver
	)

	BeforeEach(func() {
		t = GinkgoT()
		fileReader = new(fs_mocks.FileReader)
		fileWriter = new(fs_mocks.FileWriter)
		fileSystem = &fs.FileSystem{FileWriter: fileWriter, FileReader: fileReader}
		versioningClient = new(vcs_mocks.VersioningClient)
		tracker = new(core_mocks.ExecutionTracker)
		pathMatcher = new(fs_mocks.PathMatcher)
		clock = new(helper_mocks.Clock)
		initialChanges = []FileChange{{Path: "hello-world.go"}, {Path: "license.txt"}}
		includes = []string{"../fixtures/hello_*.go"}
		excludes = []string{}
		resultingChanges = []FileChange{initialChanges[0]}
		systemConfiguration = &core.Environment{
			FileSystem:       fileSystem,
			Clock:            clock,
			VersioningClient: versioningClient,
		}
		owners = []core.Owner{}
		revision = "some-sha"
		configurationResolver = &core.ConfigurationResolver{
			Environment:      systemConfiguration,
			ExecutionTracker: tracker,
			PathMatcher:      pathMatcher,
		}
	})

	AfterEach(func() {
		fileReader.AssertExpectations(t)
		fileWriter.AssertExpectations(t)
		versioningClient.AssertExpectations(t)
		tracker.AssertExpectations(t)
		pathMatcher.AssertExpectations(t)
		clock.AssertExpectations(t)
	})

	It("pre-computes the final configuration", func() {
		configuration := newConfiguration(includes, excludes, owners, "SlashSlash")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(unchangedHeaderContents(plainHeader, owners, revision), nil)
		versioningClient.On("GetChanges", revision).Return(initialChanges, nil)
		pathMatcher.On("MatchFiles", initialChanges, includes, excludes, fileSystem).Return(resultingChanges)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		Expect(err).To(BeNil())
		Expect(render(changeSet.Template, HeaderData{})).To(Equal("// Copyright 2018 ACME Labs\n//\n// Some fictional license"))
		Expect(onlyPaths(changeSet.Files)).To(Equal([]FileChange{{Path: "hello-world.go"}}))
	})

	It("pre-computes the final configuration with dashdash comment style", func() {
		configuration := newConfiguration(includes, excludes, owners, "DashDash")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(unchangedHeaderContents(plainHeader, owners, revision), nil)
		versioningClient.On("GetChanges", revision).Return(initialChanges, nil)
		pathMatcher.On("MatchFiles", initialChanges, includes, excludes, fileSystem).Return(resultingChanges)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		Expect(err).To(BeNil())
		Expect(render(changeSet.Template, HeaderData{})).To(Equal("-- Copyright 2018 ACME Labs\n--\n-- Some fictional license"))
		Expect(onlyPaths(changeSet.Files)).To(Equal([]FileChange{{Path: "hello-world.go"}}))
	})

	It("pre-computes the final configuration with hash comment style", func() {
		configuration := newConfiguration(includes, excludes, owners, "Hash")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(unchangedHeaderContents(plainHeader, owners, revision), nil)
		versioningClient.On("GetChanges", revision).Return(initialChanges, nil)
		pathMatcher.On("MatchFiles", initialChanges, includes, excludes, fileSystem).Return(resultingChanges)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		Expect(err).To(BeNil())
		Expect(render(changeSet.Template, HeaderData{})).To(Equal("# Copyright 2018 ACME Labs\n#\n# Some fictional license"))
		Expect(onlyPaths(changeSet.Files)).To(Equal([]FileChange{{Path: "hello-world.go"}}))
	})

	It("pre-computes the header contents with SlashStar comment style", func() {
		configuration := newConfiguration(includes, excludes, owners, "SlashStar")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(unchangedHeaderContents(plainHeader, owners, revision), nil)
		versioningClient.On("GetChanges", revision).Return(initialChanges, nil)
		pathMatcher.On("MatchFiles", initialChanges, includes, excludes, fileSystem).Return(resultingChanges)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		Expect(err).To(BeNil())
		Expect(render(changeSet.Template, HeaderData{})).To(Equal(`/*
 * Copyright 2018 ACME Labs
 *
 * Some fictional license
 */`))
		Expect(onlyPaths(changeSet.Files)).To(Equal([]FileChange{{Path: "hello-world.go"}}))
	})

	It("renders the header with one copyright line per owner", func() {
		owners = []core.Owner{
			{Identifier: "Florent Biville", Emails: []string{"florent@example.com"}, Since: "old-sha"},
			{Identifier: "Jorge Araya", Emails: []string{"jorge@example.com"}, Since: "new-sha"},
		}
		configuration := newConfiguration(includes, excludes, owners, "Hash")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(unchangedHeaderContents(ownerLoopHeader, owners, revision), nil)
		versioningClient.On("OwnerWindows", []string{"old-sha", "new-sha"}).
			Return([]Window{{Since: year(2018), Until: year(2021)}, {Since: year(2021)}}, nil)
		versioningClient.On("AuthorEmails").Return([]string{"florent@example.com", "jorge@example.com"}, nil)
		versioningClient.On("AuthorNames").Return([]string{"Florent Biville", "Jorge Araya"}, nil)
		versioningClient.On("GetChanges", revision).Return(initialChanges, nil)
		pathMatcher.On("MatchFiles", initialChanges, includes, excludes, fileSystem).Return(resultingChanges)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		Expect(err).To(BeNil())
		Expect(render(changeSet.Template, HeaderData{Owners: []OwnerData{
			{Owner: "Florent Biville", YearStart: "2018", YearEnd: "2019"},
			{Owner: "Jorge Araya", YearStart: "2021", YearEnd: "2021"},
		}})).To(Equal("# Copyright 2018-2019 Florent Biville\n# Copyright 2021 Jorge Araya"))
	})

	It("pre-computes a regex that allows to detect headers", func() {
		configuration := newConfiguration(includes, excludes, owners, "SlashStar")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(unchangedHeaderContents(plainHeader, owners, revision), nil)
		versioningClient.On("GetChanges", revision).Return(initialChanges, nil)
		pathMatcher.On("MatchFiles", initialChanges, includes, excludes, fileSystem).Return(resultingChanges)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		regex := changeSet.HeaderRegex
		Expect(err).To(BeNil())
		Expect(regex.MatchString("// Copyright 2018 ACME Labs\n// Some fictional license")).To(BeTrue(),
			"Regex should match contents with a different comment style")
		Expect(regex.MatchString("# Copyright 2018 ACME Labs\n# Some fictional license")).To(BeTrue(),
			"Regex should match contents with a different comment style")
		Expect(regex.MatchString(`/*
 * Copyright 2018 ACME Labs
 *
 * Some fictional license
 */`)).To(BeTrue(), "Regex should match contents with a different comment style and empty lines")
	})

	It("detects the header written for several owners", func() {
		owners = []core.Owner{
			{Identifier: "Florent Biville", Emails: []string{"florent@example.com"}, Since: "old-sha"},
			{Identifier: "Jorge Araya", Emails: []string{"jorge@example.com"}, Since: "new-sha"},
		}
		configuration := newConfiguration(includes, excludes, owners, "SlashStar")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(unchangedHeaderContents(ownerLoopHeader, owners, revision), nil)
		versioningClient.On("OwnerWindows", []string{"old-sha", "new-sha"}).
			Return([]Window{{Since: year(2018), Until: year(2021)}, {Since: year(2021)}}, nil)
		versioningClient.On("AuthorEmails").Return([]string{"florent@example.com", "jorge@example.com"}, nil)
		versioningClient.On("AuthorNames").Return([]string{"Florent Biville", "Jorge Araya"}, nil)
		versioningClient.On("GetChanges", revision).Return(initialChanges, nil)
		pathMatcher.On("MatchFiles", initialChanges, includes, excludes, fileSystem).Return(resultingChanges)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		Expect(err).To(BeNil())
		Expect(changeSet.HeaderRegex.MatchString(`/*
 * Copyright 2018-2019 Someone Else
 * Copyright 2020-2021 Another Person
 */`)).To(BeTrue(), "Regex should match one line per owner")
	})

	It("computes the header regex based on previous configuration", func() {
		configuration := newConfiguration(includes, excludes, owners, "SlashSlash")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(&core.VersionedHeaderTemplate{
				Current:  template("new\nheader {{.StartYear}}", nil),
				Revision: revision,
				Previous: template("{{.Notice}} - old\nheader", nil),
			}, nil)
		pathMatcher.On("ScanAllFiles", includes, excludes, fileSystem).Return(resultingChanges, nil)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		regex := changeSet.HeaderRegex
		Expect(err).To(BeNil())
		Expect(regex.MatchString("// Redding - old\n// header")).To(BeTrue(),
			"Regex should match headers generated from previous run")
	})

	It("scans from the oldest affected owner revision when only the owners changed", func() {
		owners = []core.Owner{{Identifier: "Jorge Araya", Emails: []string{"jorge@example.com"}, Since: "new-sha"}}
		previousOwners := []core.Owner{{Identifier: "Florent Biville", Emails: []string{"florent@example.com"}, Since: "old-sha"}}
		configuration := newConfiguration(includes, excludes, owners, "Hash")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(&core.VersionedHeaderTemplate{
				Current:  template(ownerLoopHeader, owners),
				Previous: template(ownerLoopHeader, previousOwners),
				Revision: revision,
			}, nil)
		versioningClient.On("OwnerWindows", []string{"new-sha"}).
			Return([]Window{{Since: year(2021)}}, nil)
		versioningClient.On("AuthorEmails").Return([]string{"jorge@example.com"}, nil)
		versioningClient.On("AuthorNames").Return([]string{"Jorge Araya"}, nil)
		versioningClient.On("OwnerWindows", []string{"new-sha", "old-sha"}).
			Return([]Window{{Since: year(2021)}, {Since: year(2018)}}, nil)
		versioningClient.On("GetChanges", "old-sha").Return(initialChanges, nil)
		pathMatcher.On("MatchFiles", initialChanges, includes, excludes, fileSystem).Return(resultingChanges)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		Expect(err).To(BeNil())
		Expect(onlyPaths(changeSet.Files)).To(Equal([]FileChange{{Path: "hello-world.go"}}))
	})

	It("triggers a full scan when the header template changed", func() {
		configuration := newConfiguration(includes, excludes, owners, "Hash")
		tracker.On("RetrieveVersionedTemplate", configuration).
			Return(&core.VersionedHeaderTemplate{
				Current:  template("new header", owners),
				Previous: template("old header", owners),
				Revision: revision,
			}, nil)
		pathMatcher.On("ScanAllFiles", includes, excludes, fileSystem).Return(resultingChanges, nil)
		versioningClient.On("AddMetadata", resultingChanges, clock).Return(resultingChanges, nil)

		changeSet, err := configurationResolver.ResolveEagerly(configuration)

		Expect(err).To(BeNil())
		Expect(onlyPaths(changeSet.Files)).To(Equal([]FileChange{{Path: "hello-world.go"}}))
	})
})

const (
	// plainHeader is a header template without any owner loop.
	plainHeader = "Copyright 2018 ACME Labs\n\nSome fictional license"
	// ownerLoopHeader is a header template with one copyright line per owner.
	ownerLoopHeader = "{{range $i, $o := .Owners}}{{if $i}}\n{{end}}Copyright {{$o.YearRange}} {{$o.Owner}}{{end}}"
)

// newConfiguration builds the configuration under test.
func newConfiguration(includes []string, excludes []string, owners []core.Owner, style string) *core.Configuration {
	return &core.Configuration{
		HeaderFile:   "some-header",
		CommentStyle: style,
		Includes:     includes,
		Excludes:     excludes,
		Owners:       owners,
	}
}

// unchangedHeaderContents returns a versioned header template whose current and
// previous versions are the same.
func unchangedHeaderContents(lines string, owners []core.Owner, revision string) *core.VersionedHeaderTemplate {
	unchangedTemplate := template(lines, owners)
	return &core.VersionedHeaderTemplate{
		Current:  unchangedTemplate,
		Revision: revision,
		Previous: unchangedTemplate,
	}
}

// template builds a header template from a multi-line string.
func template(lines string, owners []core.Owner) *core.HeaderTemplate {
	return &core.HeaderTemplate{
		Lines:  strings.Split(lines, "\n"),
		Owners: owners,
	}
}

// render executes the given header template with the given data.
func render(headerTemplate *tpl.Template, data core.HeaderData) string {
	builder := &strings.Builder{}
	if err := headerTemplate.Execute(builder, data); err != nil {
		Fail(err.Error())
	}
	return builder.String()
}

// onlyPaths drops every metadata of the given changes, keeping their path.
func onlyPaths(changes []FileChange) []FileChange {
	result := make([]FileChange, len(changes))
	for i := range changes {
		result[i] = FileChange{
			Path: changes[i].Path,
		}
	}
	return result
}
