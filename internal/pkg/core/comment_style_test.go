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
	"encoding/json"
	"os"
	"sort"
	"strings"

	. "github.com/elzorrorebelde/remedy/internal/pkg/core"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/ginkgo/extensions/table"
	. "github.com/onsi/gomega"
)

var _ = Describe("Comment styles", func() {

	DescribeTable("are properly defined",
		func(name, openingStr, closingStr, str string) {
			style := ParseCommentStyle(name)

			Expect(style.GetName()).To(Equal(name))
			Expect(style.GetClosingString()).To(Equal(closingStr))
			Expect(style.GetOpeningString()).To(Equal(openingStr))
			Expect(style.GetString()).To(Equal(str))
		},
		Entry("matches SlashStar comment style", "SlashStar", "/*", " */", " * "),
		Entry("matches SlashSlash comment style", "SlashSlash", "", "", "// "),
		Entry("matches Hash comment style", "Hash", "", "", "# "),
		Entry("matches DashDash comment style", "DashDash", "", "", "-- "),
		Entry("matches SemiColon comment style", "SemiColon", "", "", "; "),
		Entry("matches REM comment style", "REM", "", "", "REM "),
		Entry("matches SlashStarStar comment style", "SlashStarStar", "/**", " */", " * "),
		Entry("matches XML comment style", "XML", "<!--", "-->", ""),
		Entry("matches SingleQuote comment style", "SingleQuote", "", "", "' "),
	)

	It("include only the following", func() {
		catalog := namesOf(SupportedStyleCatalog())

		Expect(catalog).To(Equal([]string{
			"DashDash",
			"Hash",
			"REM",
			"SemiColon",
			"SingleQuote",
			"SlashSlash",
			"SlashStar",
			"SlashStarStar",
			"XML",
		}))
		Expect(lowerAll(catalog)).To(Equal(sortedStylesInSchema("../../../docs/schema.json")),
			"Expected all declared styles to be included in JSON schema")
	})

	It("are parsed case-insensitively", func() {
		style := ParseCommentStyle("slashslash")

		Expect(style.GetName()).To(Equal("SlashSlash"))
	})

	DescribeTable("decorate header lines without trailing whitespace",
		func(styleName string, lines []string, expected []string) {
			result, err := ApplyComments(lines, ParseCommentStyle(styleName))

			Expect(err).NotTo(HaveOccurred())
			Expect(result).To(Equal(expected))
		},
		Entry("Hash: blank lines keep only the hash", "Hash",
			[]string{"hello", "", " \t "},
			[]string{"# hello", "#", "#"}),
		Entry("SlashSlash: tabs-only lines keep only the slashes", "SlashSlash",
			[]string{"hello", "\t\t"},
			[]string{"// hello", "//"}),
		Entry("SlashStar: whitespace-only lines keep only the star", "SlashStar",
			[]string{"hello", "   "},
			[]string{"/*", " * hello", " *", " */"}),
	)
})

// namesOf returns the sorted names of the given styles, checking that every
// style is indexed under its own name.
func namesOf(styles map[string]CommentStyle) []string {
	result := make([]string, len(styles))
	i := 0
	for key, style := range styles {
		Expect(key).To(Equal(style.GetName()), "expected indexed style name to be style name")
		result[i] = style.GetName()
		i++
	}
	sort.Strings(result)
	return result
}

// sortedStylesInSchema returns the comment style names declared by the JSON
// schema, in ascending order.
func sortedStylesInSchema(schemaFileLocation string) []string {
	bytes, err := os.ReadFile(schemaFileLocation)
	Expect(err).NotTo(HaveOccurred())
	var schema RemedySchema
	err = json.Unmarshal(bytes, &schema)
	Expect(err).NotTo(HaveOccurred())
	return schema.SortedStyleNames()
}

// RemedySchema is the part of the JSON schema this test inspects.
type RemedySchema struct {
	Properties RemedyProperties `json:"properties"`
}

type RemedyProperties struct {
	Style CommentStyleProperty `json:"style"`
}

type CommentStyleProperty struct {
	Names []string `json:"enum"`
}

// SortedStyleNames returns the declared comment style names in ascending order.
func (schema *RemedySchema) SortedStyleNames() []string {
	result := schema.Properties.Style.Names
	sort.Strings(result)
	return result
}

// lowerAll lowercases every value of the given slice, in place.
func lowerAll(catalog []string) []string {
	for i, value := range catalog {
		catalog[i] = strings.ToLower(value)
	}
	return catalog
}
