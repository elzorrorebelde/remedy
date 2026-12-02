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

package helper_test

import (
	"strconv"

	. "github.com/elzorrorebelde/remedy/internal/pkg/helper"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

// The expectations in this suite describe the output of GNU diffutils (3.12)
// in its default "normal" format with LC_ALL=C. Inputs are quoted with
// strconv.Quote unless a case is marked as unquoted, which passes them
// literally (the "echo -e"-style input handling).
//
// The inputs follow the "echo -e" model: the comparison is made against the
// files "input + \n", so "" is a file holding a single empty line, not an
// empty file. Consequently both sides always end with a newline and GNU never
// emits its locale-dependent "\ No newline at end of file" marker. Each
// contiguous change block must be reported as its own command, and
// append/delete commands (a/d) must be used whenever one side of a block is
// empty.
var _ = Describe("Diff", func() {
	type diffCase struct {
		name     string
		before   string
		after    string
		expected string
		unquoted bool
	}

	cases := []diffCase{
		// Cases that predate the GNU compatibility suite. Remember that ""
		// holds a single empty line in the "echo -e" model.
		{
			name:     "just works",
			before:   "foo\nbar\nbaz",
			after:    "foo\nfighters\nbaz",
			expected: "2c2\n< bar\n---\n> fighters\n",
		},
		{
			name:     "produces an empty string if the contents are the same",
			before:   "foo",
			after:    "foo",
			expected: "",
			unquoted: true,
		},
		{
			name:     "is okay if X is empty and Y inserts a string",
			before:   "",
			after:    "foo",
			expected: "1c1\n< \n---\n> foo\n",
		},
		{
			name:     "display a range correctly",
			before:   "",
			after:    "foo\nbar\nbaz",
			expected: "1c1,3\n< \n---\n> foo\n> bar\n> baz\n",
		},

		// Empty lines must be reported like any other line.
		{
			name:     "inserts an empty line in the middle",
			before:   "a\nb\nc\n",
			after:    "a\n\nb\nc\n",
			expected: "1a2\n> \n",
		},
		{
			name:     "deletes an empty line in the middle",
			before:   "a\n\nb\nc\n",
			after:    "a\nb\nc\n",
			expected: "2d1\n< \n",
		},
		{
			name:     "replaces a line with an empty line",
			before:   "a\nx\nc\n",
			after:    "a\n\nc\n",
			expected: "2c2\n< x\n---\n> \n",
		},
		{
			name:     "replaces an empty line with a line",
			before:   "a\n\nc\n",
			after:    "a\nx\nc\n",
			expected: "2c2\n< \n---\n> x\n",
		},
		{
			name:     "appends an empty line at the end",
			before:   "a\nb\n",
			after:    "a\nb\n\n",
			expected: "3a4\n> \n",
		},
		{
			name:     "inserts several empty lines",
			before:   "a\nb\n",
			after:    "a\n\n\nb\n",
			expected: "1a2,3\n> \n> \n",
		},
		{
			name:     "deletes an empty line before the last line",
			before:   "a\nb\n\nc\n",
			after:    "a\nb\nc\n",
			expected: "3d2\n< \n",
		},
		{
			name:     "inserts two empty lines after an initial empty line",
			before:   "",
			after:    "\n\n",
			expected: "1a2,3\n> \n> \n",
		},
		{
			name:     "deletes two empty lines after an initial empty line",
			before:   "\n\n",
			after:    "",
			expected: "2,3d1\n< \n< \n",
		},
		// Normal format has no context: changes separated by unchanged lines
		// are reported as separate commands, even across long gaps.
		{
			name:     "keeps two changes separated by one line apart",
			before:   "a\nb\nc\n",
			after:    "A\nb\nC\n",
			expected: "1c1\n< a\n---\n> A\n3c3\n< c\n---\n> C\n",
		},
		{
			name:     "keeps two changes separated by two lines apart",
			before:   "a\nb\nc\nd\n",
			after:    "A\nb\nc\nD\n",
			expected: "1c1\n< a\n---\n> A\n4c4\n< d\n---\n> D\n",
		},
		{
			name:     "keeps two changes separated by three lines apart",
			before:   "a\nb\nc\nd\ne\n",
			after:    "A\nb\nc\nd\nE\n",
			expected: "1c1\n< a\n---\n> A\n5c5\n< e\n---\n> E\n",
		},
		{
			name:     "keeps two changes separated by six lines apart",
			before:   "a\nb\nc\nd\ne\nf\ng\nh\n",
			after:    "A\nb\nc\nd\ne\nf\ng\nH\n",
			expected: "1c1\n< a\n---\n> A\n8c8\n< h\n---\n> H\n",
		},
		{
			name:     "keeps three change blocks apart",
			before:   "a\nb\nc\nd\ne\nf\ng\n",
			after:    "A\nb\nC\nd\ne\nF\ng\n",
			expected: "1c1\n< a\n---\n> A\n3c3\n< c\n---\n> C\n6c6\n< f\n---\n> F\n",
		},
		// Pure insertions and deletions use "a" and "d" commands, not "c".
		{
			name:     "prepends a line",
			before:   "b\n",
			after:    "a\nb\n",
			expected: "0a1\n> a\n",
		},
		{
			name:     "appends a line",
			before:   "a\nb",
			after:    "a\nb\nc",
			expected: "2a3\n> c\n",
		},
		{
			name:     "deletes the first line",
			before:   "a\nb\n",
			after:    "b\n",
			expected: "1d0\n< a\n",
		},
		{
			name:     "deletes the last line",
			before:   "a\nb",
			after:    "a",
			expected: "2d1\n< b\n",
		},
		{
			name:     "inserts two lines before an initial empty line",
			before:   "",
			after:    "a\nb\n",
			expected: "0a1,2\n> a\n> b\n",
		},
		{
			name:     "deletes all lines but the trailing empty line",
			before:   "a\nb\n",
			after:    "",
			expected: "1,2d0\n< a\n< b\n",
		},
		{
			name:     "deletes several lines in the middle",
			before:   "a\nb\nc\nd\n",
			after:    "a\nd\n",
			expected: "2,3d1\n< b\n< c\n",
		},
		{
			name:     "inserts several lines in the middle",
			before:   "a\nd\n",
			after:    "a\nb\nc\nd\n",
			expected: "1a2,3\n> b\n> c\n",
		},
		// Replacement ranges must follow the changed lines only.
		{
			name:     "replaces two lines with two lines",
			before:   "a\nb\n",
			after:    "x\ny\n",
			expected: "1,2c1,2\n< a\n< b\n---\n> x\n> y\n",
		},
		{
			name:     "replaces two lines with one",
			before:   "a\nb\n",
			after:    "x\n",
			expected: "1,2c1\n< a\n< b\n---\n> x\n",
		},
		{
			name:     "replaces two lines with three",
			before:   "a\nb\n",
			after:    "x\ny\nz\n",
			expected: "1,2c1,3\n< a\n< b\n---\n> x\n> y\n> z\n",
		},
		{
			name:     "changes the first line",
			before:   "a\nb\nc\n",
			after:    "A\nb\nc\n",
			expected: "1c1\n< a\n---\n> A\n",
		},
		{
			name:     "changes the last line",
			before:   "a\nb\nc\n",
			after:    "a\nb\nC\n",
			expected: "3c3\n< c\n---\n> C\n",
		},
		{
			name:     "returns an empty string for identical multiline contents",
			before:   "a\nb\nc\n",
			after:    "a\nb\nc\n",
			expected: "",
		},
	}

	for _, c := range cases {
		c := c
		It(c.name, func() {
			before, after := c.before, c.after
			if !c.unquoted {
				before, after = strconv.Quote(before), strconv.Quote(after)
			}

			result, err := Diff(before, after)

			Expect(err).To(BeNil())
			Expect(result).To(Equal(c.expected))
		})
	}
})
