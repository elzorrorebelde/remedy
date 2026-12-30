/*
 * Copyright 2019-2020 Florent Biville (@fbiville)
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
	"io"

	"github.com/elzorrorebelde/remedy/internal/pkg/core"
	styles "github.com/elzorrorebelde/remedy/internal/pkg/core/comment_styles"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("Template parser", func() {

	var (
		yearRangeTemplate core.HeaderTemplate
		loopTemplate      core.HeaderTemplate
		owners            []core.Owner
	)

	BeforeEach(func() {
		owners = []core.Owner{
			{Identifier: "Florent Biville", Emails: []string{"florent@example.com"}, Since: "old-sha"},
			{Identifier: "Jorge Araya", Emails: []string{"jorge@example.com"}, Since: "new-sha"},
		}
		yearRangeTemplate = core.HeaderTemplate{
			Lines:  []string{"Copyright (c) {{.YearRange}}"},
			Owners: owners,
		}
		loopTemplate = core.HeaderTemplate{
			Lines:  []string{"{{range .Owners}}Copyright {{.YearRange}} {{.Owner}}", "{{end}}"},
			Owners: owners,
		}
	})

	It("compiles the template with the comment style applied", func() {
		versionedTemplate := &core.VersionedHeaderTemplate{
			Previous: &yearRangeTemplate,
			Current:  &yearRangeTemplate,
			Revision: "",
		}

		result, err := core.ParseTemplate(versionedTemplate, styles.Hash{})

		Expect(err).NotTo(HaveOccurred())
		Expect(render(result.Template, core.HeaderData{YearRange: "2018-2019"})).To(Equal("# Copyright (c) 2018-2019"))
	})

	It("computes a regex that detects headers with other years", func() {
		versionedTemplate := &core.VersionedHeaderTemplate{
			Previous: &yearRangeTemplate,
			Current:  &yearRangeTemplate,
			Revision: "",
		}

		result, err := core.ParseTemplate(versionedTemplate, styles.SlashSlash{})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.DetectionRegex.MatchString("// Copyright (c) 2018")).To(BeTrue())
		Expect(result.DetectionRegex.MatchString("// Copyright (c) 2009-2012")).To(BeTrue())
	})

	It("detects any number of copyright lines, as each file lists its own owners", func() {
		versionedTemplate := &core.VersionedHeaderTemplate{
			Previous: &loopTemplate,
			Current:  &loopTemplate,
			Revision: "",
		}

		result, err := core.ParseTemplate(versionedTemplate, styles.SlashStar{})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.DetectionRegex.MatchString(`/*
 * Copyright 2018-2019 Someone Else
 * Copyright 2020-2021 Another Person
 */`)).To(BeTrue(), "matches one line per owner of the previous execution")
		Expect(result.DetectionRegex.MatchString(`/*
 * Copyright 2018-2019 Someone Else
 */`)).To(BeTrue(), "matches a file owned by a single author")
		Expect(result.DetectionRegex.MatchString(`/*
 * Copyright 2018-2019 Someone Else
 * Copyright 2020-2021 Another Person
 * Copyright 2022 Another One
 */`)).To(BeTrue(), "matches a file owned by three authors")
	})

	It("computes a regex that detects headers with newline differences", func() {
		versionedTemplate := &core.VersionedHeaderTemplate{
			Previous: &core.HeaderTemplate{Lines: []string{"hello", "world"}, Owners: owners},
			Current:  &core.HeaderTemplate{Lines: []string{"hello", "world"}, Owners: owners},
			Revision: "",
		}

		result, err := core.ParseTemplate(versionedTemplate, styles.SlashSlash{})

		Expect(err).NotTo(HaveOccurred())
		Expect(render(result.Template, core.HeaderData{})).To(Equal("// hello\n// world"))
		Expect(result.DetectionRegex.MatchString("// hello\n// world")).To(BeTrue(), "matches exact contents")
		Expect(result.DetectionRegex.MatchString("\n// hello\n\n\n\n// world\n\n")).To(BeTrue(), "matches with extra newlines")
		Expect(result.DetectionRegex.MatchString("\n// hello\n// \n// \n\n// world\n// \n\n")).To(BeTrue(), "matches with extra commented empty lines")
	})

	It("detects previous headers written with trailing whitespace on blank lines", func() {
		versionedTemplate := &core.VersionedHeaderTemplate{
			Previous: &loopTemplate,
			Current:  &loopTemplate,
			Revision: "",
		}

		result, err := core.ParseTemplate(versionedTemplate, styles.Hash{})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.DetectionRegex.MatchString("# Copyright 2018-2019 Someone Else\n# \n# Copyright 2020-2021 Another Person")).To(BeTrue(),
			"matches the header written with a trailing space on blank comment lines")
		Expect(result.DetectionRegex.MatchString("# Copyright 2018-2019 Someone Else\n#\n# Copyright 2020-2021 Another Person")).To(BeTrue(),
			"matches the header without trailing whitespace")
	})

	It("fails when the template references parameters that no longer exist", func() {
		legacyTemplate := core.HeaderTemplate{Lines: []string{"Copyright {{.Year}} {{.Owner}}"}}

		versionedTemplate := &core.VersionedHeaderTemplate{
			Previous: &legacyTemplate,
			Current:  &legacyTemplate,
			Revision: "",
		}

		result, err := core.ParseTemplate(versionedTemplate, styles.Hash{})

		Expect(err).NotTo(HaveOccurred())
		executeErr := result.Template.Execute(io.Discard, core.HeaderData{})
		Expect(executeErr).To(MatchError(ContainSubstring("can't evaluate field Year")), "legacy free-form parameters are gone")
	})
})
