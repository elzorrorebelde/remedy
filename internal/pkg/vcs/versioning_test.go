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

package vcs_test

import (
	. "github.com/elzorrorebelde/remedy/internal/pkg/vcs"
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs_mocks"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
	"time"
)

var _ = Describe("VCS", func() {

	var (
		t       GinkgoTInterface
		vcs     Vcs
		vcsMock *vcs_mocks.Vcs
	)

	BeforeEach(func() {
		t = GinkgoT()
		vcs = new(vcs_mocks.Vcs)
		vcsMock = vcs.(*vcs_mocks.Vcs)

	})

	AfterEach(func() {
		vcsMock.AssertExpectations(t)
	})

	It("retrieves committed changes", func() {
		vcsMock.On("Diff", []string{"--name-status", "origin/master..HEAD"}).Return(`M	.gitignore
M	configuration.go
D	header.go
D	header_test.go
R099	line_comment.go	core/line_comment.go
A	license-header.txt
`, nil)

		changes, err := GetCommittedChanges(vcs, "origin/master")

		Expect(err).To(BeNil())
		Expect(changes).To(Equal([]FileChange{
			{Path: ".gitignore"},
			{Path: "configuration.go"},
			{Path: "core/line_comment.go"},
			{Path: "license-header.txt"},
		}))
	})

	It("retrieves uncommitted files", func() {
		vcsMock.On("Status", []string{"--porcelain"}).Return(` M Gopkg.lock
 D main.go
?? build.sh
?? git.go
`, nil)

		changes, err := GetUncommittedChanges(vcs)

		Expect(err).To(BeNil())
		Expect(changes).To(Equal([]FileChange{
			{Path: "Gopkg.lock"},
			{Path: "build.sh"},
			{Path: "git.go"},
		}))
	})

	It("retrieves no changes when everything is committed", func() {
		vcsMock.On("Status", []string{"--porcelain"}).Return(` M Gopkg.lock
 D main.go
?? build.sh
?? git.go
`, nil)

		changes, err := GetUncommittedChanges(vcs)

		Expect(err).To(BeNil())
		Expect(changes).To(Equal([]FileChange{
			{Path: "Gopkg.lock"},
			{Path: "build.sh"},
			{Path: "git.go"},
		}))
	})

	Describe("retrieves file history", func() {

		var (
			logArguments []string
			fakeTime     FakeTime
		)

		BeforeEach(func() {
			logArguments = []string{"--follow", "--name-status", "--format=%at %ae %an", "--"}
			fakeTime = FakeTime{timestamp: fakeNow}
		})

		It("retrieves the first and last commit years", func() {
			vcsMock.On("Log", append(logArguments, "somefile.go")).Return(`1537974554 florent@example.com Florent Biville

M	somefile.go
1537844925 jorge@example.com Jorge Araya

M	somefile.go
1499817600 florent@example.com Florent Biville

A	cmd/commands/ginkgo_suite_test.go
`, nil)

			history, err := GetFileHistory(vcs, "somefile.go", FakeTime{})

			Expect(err).To(BeNil())
			Expect(history.CreationYear).To(Equal(2017))
			Expect(history.LastEditionYear).To(Equal(2018))
			Expect(history.Commits).To(Equal([]Commit{
				{Timestamp: 1537974554, Email: "florent@example.com", Author: "Florent Biville"},
				{Timestamp: 1537844925, Email: "jorge@example.com", Author: "Jorge Araya"},
				{Timestamp: 1499817600, Email: "florent@example.com", Author: "Florent Biville"},
			}))
		})

		It("keeps the author email and year of every commit", func() {
			vcsMock.On("Log", append(logArguments, "somefile.go")).Return(`405561600 jorge@example.com Jorge Araya

A	somefile.go
`, nil)

			history, err := GetFileHistory(vcs, "somefile.go", fakeTime)

			Expect(err).To(BeNil())
			Expect(history.Commits).To(HaveLen(1))
			Expect(history.Commits[0].Email).To(Equal("jorge@example.com"))
			Expect(history.Commits[0].Year()).To(Equal(1982))
		})

		It("returns current year for unversioned files", func() {
			vcsMock.On("Log", append(logArguments, "somefile.go")).Return(``, nil)
			currentYear := fakeTime.Now().Year()

			history, err := GetFileHistory(vcs, "somefile.go", fakeTime)

			Expect(err).To(BeNil())
			Expect(history.CreationYear).To(Equal(currentYear))
			Expect(history.LastEditionYear).To(Equal(currentYear))
		})

		It("returns the commit year for both creation and last edition year when file has been committed only once", func() {
			vcsMock.On("Log", append(logArguments, "somefile.go")).Return(`405561600 jorge@example.com Jorge Araya

A	somefile.go
`, nil)
			history, err := GetFileHistory(vcs, "somefile.go", fakeTime)

			Expect(err).To(BeNil())
			Expect(history.CreationYear).To(Equal(1982))
			Expect(history.LastEditionYear).To(Equal(1982))
		})

		It("ignores commits which are pure renames", func() {
			vcsMock.On("Log", append(logArguments, "pkg/core/ginkgo_suite_test.go")).
				Return(`1551657600 florent@example.com Florent Biville

R100	cmd/commands/ginkgo_suite_test.go	pkg/core/ginkgo_suite_test.go
1531499156 florent@example.com Florent Biville

A	cmd/commands/ginkgo_suite_test.go
`, nil)
			history, err := GetFileHistory(vcs, "pkg/core/ginkgo_suite_test.go", fakeTime)

			Expect(err).To(BeNil())
			Expect(history.CreationYear).To(Equal(2018))
			Expect(history.LastEditionYear).To(Equal(2018))
		})

		It("ignores commits which are pure copies", func() {
			vcsMock.On("Log", append(logArguments, "pkg/core/ginkgo_suite_test.go")).
				Return(`1551657600 florent@example.com Florent Biville

C100	cmd/commands/ginkgo_suite_test.go	pkg/core/ginkgo_suite_test.go
1531499156 florent@example.com Florent Biville

A	cmd/commands/ginkgo_suite_test.go
`, nil)
			history, err := GetFileHistory(vcs, "pkg/core/ginkgo_suite_test.go", fakeTime)

			Expect(err).To(BeNil())
			Expect(history.CreationYear).To(Equal(2018))
			Expect(history.LastEditionYear).To(Equal(2018))
		})

		It("should fail on invalid output", func() {
			vcsMock.On("Log", append(logArguments, "somefile.go")).Return(`wat
saywat
`, nil)

			_, err := GetFileHistory(vcs, "somefile.go", fakeTime)

			Expect(err).To(MatchError("could not parse timestamp (line 1) of file \"somefile.go\" history. Full commit log below\nwat\nsaywat\n"))
		})

	})
})

// FakeTime is a clock frozen at the given Unix timestamp.
type FakeTime struct {
	timestamp int64
}

// Now returns the frozen timestamp.
func (t FakeTime) Now() time.Time {
	return time.Unix(t.timestamp, 0)
}

const fakeNow = 510278400 // 4th of March, 1986
