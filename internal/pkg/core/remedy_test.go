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
	"os"
	"regexp"
	tpl "text/template"

	"github.com/elzorrorebelde/remedy/internal/pkg/core"
	"github.com/elzorrorebelde/remedy/internal/pkg/fs"
	"github.com/elzorrorebelde/remedy/internal/pkg/fs_mocks"
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/ginkgo/extensions/table"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remedy", func() {

	var (
		t          GinkgoTInterface
		fileReader *fs_mocks.FileReader
		fileWriter *fs_mocks.FileWriter
		fileSystem *fs.FileSystem
		remedy     *core.Remedy
		delimiter  string
	)

	BeforeEach(func() {
		t = GinkgoT()
		fileReader = new(fs_mocks.FileReader)
		fileWriter = new(fs_mocks.FileWriter)
		fileSystem = &fs.FileSystem{FileWriter: fileWriter, FileReader: fileReader}
		remedy = &core.Remedy{Fs: fileSystem, Clock: FakeClock{}}
		delimiter = "\n\n"
	})

	AfterEach(func() {
		fileReader.AssertExpectations(t)
		fileWriter.AssertExpectations(t)
	})

	It("writes the header of matched files", func() {
		header := "// some multi-line header\n// with some text"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On(
			"Write",
			[]byte(header+delimiter+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("some multi-line header", "with some text"),
			Template:    parse("// some multi-line header \n// with some text"),
			Files:       []vcs.FileChange{{Path: fileName}},
		}

		remedy.Run(&configuration)
	})

	It("does not touch a file whose header is already up to date", func() {
		header := "// some multi-line header\n// with some text"
		fileName := "some-file-1"
		fileContents := header + delimiter + "hello\nworld"
		fileReader.On("Read", fileName).
			Return([]byte(fileContents), nil).
			Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("some multi-line header", "with some text"),
			Template:    parse("// some multi-line header \n// with some text"),
			Files:       []vcs.FileChange{{Path: fileName}},
		}

		remedy.Run(&configuration)

		fileWriter.AssertNotCalled(t, "Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend)
	})

	It("updates the header according to the comment style", func() {
		oldHeader := "// some multi-line header\n// with some text"
		newHeader := `/*
* some multi-line header
* with some text
*/`
		fakeFile := new(fs_mocks.File)
		commentlessContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(oldHeader+delimiter+commentlessContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On(
			"Write",
			[]byte(newHeader+delimiter+commentlessContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("some multi-line header", "with some text"),
			Template:    parse("/*\n* some multi-line header\n* with some text\n*/"),
			Files:       []vcs.FileChange{{Path: fileName}},
		}

		remedy.Run(&configuration)
	})

	DescribeTable("writes headers rendered from multi-line loops without trailing whitespace",
		func(templateSource string, newHeader string) {
			fakeFile := new(fs_mocks.File)
			fileContents := "hello\nworld"
			fileName := "some-file-1"
			fileReader.On("Read", fileName).
				Return([]byte(fileContents), nil).
				Once()
			fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
				Return(fakeFile, nil).
				Once()
			fakeFile.On("Write", []byte(newHeader+delimiter+fileContents)).Return(nil).Once()
			fakeFile.On("Close").Return(nil).Once()

			configuration := core.ChangeSet{
				HeaderRegex: getRegex("Copyright {{.YearRange}} {{.Owner}}"),
				Template:    parse(templateSource),
				Owners: []core.Owner{
					{Identifier: "Florent Biville", Emails: []string{"florent@example.com"}, Since: "old-sha"},
					{Identifier: "Jorge Araya", Emails: []string{"jorge@example.com"}, Since: "new-sha"},
				},
				Windows: []vcs.Window{{Since: year(2018), Until: year(2021)}, {Since: year(2021)}},
				Files: []vcs.FileChange{{
					Path:            fileName,
					CreationYear:    2018,
					LastEditionYear: 2026,
					Commits: []vcs.Commit{
						{Timestamp: year(2026), Email: "jorge@example.com"},
						{Timestamp: year(2021), Email: "jorge@example.com"},
						{Timestamp: year(2019), Email: "florent@example.com"},
						{Timestamp: year(2018), Email: "florent@example.com"},
					},
				}},
			}

			remedy.Run(&configuration)
		},
		Entry("SlashSlash",
			"// {{range .Owners}}Copyright {{.YearRange}} {{.Owner}}\n// {{end}}",
			"// Copyright 2018-2019 Florent Biville\n// Copyright 2021-2026 Jorge Araya\n//"),
		Entry("Hash",
			"# {{range .Owners}}Copyright {{.YearRange}} {{.Owner}}\n# {{end}}",
			"# Copyright 2018-2019 Florent Biville\n# Copyright 2021-2026 Jorge Araya\n#"),
		Entry("SlashStar",
			"/*\n * {{range .Owners}}Copyright {{.YearRange}} {{.Owner}}\n * {{end}}\n */",
			"/*\n * Copyright 2018-2019 Florent Biville\n * Copyright 2021-2026 Jorge Araya\n *\n */"),
	)

	It("writes one copyright line per owner with the years of its commits", func() {
		newHeader := "// Copyright 2018-2019 Florent Biville\n// Copyright 2021-2026 Jorge Araya"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On("Write", []byte(newHeader+delimiter+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("Copyright {{.YearRange}} {{.Owner}}"),
			Template:    parse("{{range $i, $o := .Owners}}{{if $i}}\n{{end}}// Copyright {{$o.YearRange}} {{$o.Owner}}{{end}}"),
			Owners: []core.Owner{
				{Identifier: "Florent Biville", Emails: []string{"florent@example.com"}, Since: "old-sha"},
				{Identifier: "Jorge Araya", Emails: []string{"jorge@example.com"}, Since: "new-sha"},
			},
			Windows: []vcs.Window{{Since: year(2018), Until: year(2021)}, {Since: year(2021)}},
			Files: []vcs.FileChange{{
				Path:            fileName,
				CreationYear:    2018,
				LastEditionYear: 2026,
				Commits: []vcs.Commit{
					{Timestamp: year(2026), Email: "jorge@example.com"},
					{Timestamp: year(2021), Email: "jorge@example.com"},
					{Timestamp: year(2019), Email: "florent@example.com"},
					{Timestamp: year(2018), Email: "florent@example.com"},
				},
			}},
		}

		remedy.Run(&configuration)
	})

	It("does not write the copyright line of an owner without commits in the file", func() {
		newHeader := "// Copyright 2018-2019 Florent Biville"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On("Write", []byte(newHeader+delimiter+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("Copyright {{.YearRange}} {{.Owner}}"),
			Template:    parse("{{range $i, $o := .Owners}}{{if $i}}\n{{end}}// Copyright {{$o.YearRange}} {{$o.Owner}}{{end}}"),
			Owners: []core.Owner{
				{Identifier: "Florent Biville", Emails: []string{"florent@example.com"}, Since: "old-sha"},
				{Identifier: "Jorge Araya", Emails: []string{"jorge@example.com"}, Since: "new-sha"},
			},
			Windows: []vcs.Window{{Since: year(2018), Until: year(2021)}, {Since: year(2021)}},
			Files: []vcs.FileChange{{
				Path:            fileName,
				CreationYear:    2018,
				LastEditionYear: 2019,
				Commits: []vcs.Commit{
					{Timestamp: year(2019), Email: "florent@example.com"},
					{Timestamp: year(2018), Email: "florent@example.com"},
				},
			}},
		}

		remedy.Run(&configuration)
	})

	It("automatically inserts the year", func() {
		header := "// some multi-line header from 2022\n// with some text"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On(
			"Write",
			[]byte(header+delimiter+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("some multi-line header from {{.YearRange}}", "with some text"),
			Template:    parse("// some multi-line header from {{.YearRange}}\n// with some text"),
			Files:       []vcs.FileChange{{Path: fileName, CreationYear: 2022}},
		}

		remedy.Run(&configuration)
	})

	It("automatically inserts the year interval", func() {
		header := "// some multi-line header from 2022-2034\n// with some text"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On(
			"Write",
			[]byte(header+delimiter+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("some multi-line header from {{.YearRange}}", "with some text"),
			Template:    parse("// some multi-line header from {{.YearRange}}\n// with some text"),
			Files:       []vcs.FileChange{{Path: fileName, CreationYear: 2022, LastEditionYear: 2034}},
		}

		remedy.Run(&configuration)
	})

	It("automatically prevents the end year insertion if it's the same as the start year", func() {
		header := "// some multi-line header from 2022\n// with some text"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On(
			"Write",
			[]byte(header+delimiter+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("some multi-line header from {{.YearRange}}", "with some text"),
			Template:    parse("// some multi-line header from {{.YearRange}}\n// with some text"),
			Files:       []vcs.FileChange{{Path: fileName, CreationYear: 2022, LastEditionYear: 2022}},
		}

		remedy.Run(&configuration)
	})

	It("automatically inserts the start year only", func() {
		header := "// some multi-line header from 2022-present\n// with some text"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On(
			"Write",
			[]byte(header+delimiter+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("some multi-line header from {{.StartYear}}-present", "with some text"),
			Template:    parse("// some multi-line header from {{.StartYear}}-present\n// with some text"),
			Files:       []vcs.FileChange{{Path: fileName, CreationYear: 2022, LastEditionYear: 2034}},
		}

		remedy.Run(&configuration)
	})

	It("matches similar header with punctuation variation and replaces it", func() {
		oldHeader := `/*
 *   Some Header 2022 -   2023 and stuff .
 *
 */`
		newHeader := "// some header 2022-2024 and stuff"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(oldHeader+"\n\n"+fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On(
			"Write",
			[]byte(newHeader+"\n\n"+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("some header {{.YearRange}} and stuff"),
			Template:    parse("// some header {{.YearRange}} and stuff"),
			Files:       []vcs.FileChange{{Path: fileName, CreationYear: 2022, LastEditionYear: 2024}},
		}

		remedy.Run(&configuration)
	})

	It("preserves existing start year when it is lower than the configured one", func() {
		oldHeader := "// Copyright 2014 ACME"
		newHeader := "// Copyright 2014-2022 ACME"
		fakeFile := new(fs_mocks.File)
		fileContents := "hello\nworld"
		fileName := "some-file-1"
		fileReader.On("Read", fileName).
			Return([]byte(oldHeader+delimiter+fileContents), nil).
			Once()
		fileWriter.On("Open", fileName, os.O_WRONLY|os.O_TRUNC, os.ModeAppend).
			Return(fakeFile, nil).
			Once()
		fakeFile.On(
			"Write",
			[]byte(newHeader+delimiter+fileContents)).Return(nil).Once()
		fakeFile.On("Close").Return(nil).Once()

		configuration := core.ChangeSet{
			HeaderRegex: getRegex("Copyright {{.YearRange}} {{.Owner}}"),
			Template:    parse("// Copyright {{.YearRange}} ACME"),
			Files:       []vcs.FileChange{{Path: fileName, CreationYear: 2016, LastEditionYear: 2022}},
		}

		remedy.Run(&configuration)
	})

	It("replaces single future copyright header date with single commit year", func() {
		change := vcs.FileChange{
			Path:            "pkg/fileutils/abs_test.go",
			CreationYear:    2018,
			LastEditionYear: 2018,
		}
		header := `/*
 * Copyright 2019 The original author or authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */`

		startYear, endYear, err := core.ComputeCopyrightYears(&change, header)

		Expect(err).NotTo(HaveOccurred())
		Expect(startYear).To(Equal(2018))
		Expect(endYear).To(Equal(2018))
	})
})

// parse compiles the given header template.
func parse(lines string) *tpl.Template {
	return tpl.Must(tpl.New("header").Option("missingkey=error").Parse(lines))
}

// getRegex compiles the header detection regexp for the given header lines.
func getRegex(headerLines ...string) *regexp.Regexp {
	return regexp.MustCompile(core.ComputeHeaderDetectionRegex(headerLines))
}
