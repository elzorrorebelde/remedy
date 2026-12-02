/*
 * Copyright 2018-2026 Florent Biville (@fbiville), Jorge Javier Araya Navarro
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
	"time"

	. "github.com/elzorrorebelde/remedy/internal/pkg/core"
	"github.com/elzorrorebelde/remedy/internal/pkg/vcs"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("Copyright spans", func() {

	var (
		florent Owner
		jorge   Owner
		change  vcs.FileChange
	)

	BeforeEach(func() {
		florent = Owner{
			Identifier: "Florent Biville (@fbiville)",
			Emails:     []string{"fbiville@pivotal.io", "florent.biville@gmail.com"},
			Since:      "0000001",
		}
		jorge = Owner{
			Identifier: "Jorge Javier Araya Navarro",
			Emails:     []string{"jorge@esavara.cr"},
			Since:      "0000002",
		}
		change = vcs.FileChange{
			Path:            "some-file.go",
			CreationYear:    2018,
			LastEditionYear: 2026,
			Commits: []vcs.Commit{
				{Timestamp: year(2026), Email: "jorge@esavara.cr", Author: "Jorge Javier Araya Navarro"},
				{Timestamp: year(2021), Email: "jorge@esavara.cr", Author: "Jorge Javier Araya Navarro"},
				{Timestamp: year(2019), Email: "florent.biville@gmail.com", Author: "Florent Biville"},
				{Timestamp: year(2018), Email: "fbiville@pivotal.io", Author: "Florent Biville"},
			},
		}
	})

	It("gives one entry per owner with the years of its own commits", func() {
		spans, attribution := ComputeOwnerSpans(change, []Owner{florent, jorge}, nil, "", FakeClock{})

		Expect(attribution.Degraded).To(BeFalse())
		Expect(attribution.Reason).To(Equal(AttributionByEmail))
		Expect(spans).To(Equal([]OwnerData{
			{
				Owner:     "Florent Biville (@fbiville)",
				Emails:    []string{"fbiville@pivotal.io", "florent.biville@gmail.com"},
				YearStart: "2018",
				YearEnd:   "2019",
			},
			{
				Owner:     "Jorge Javier Araya Navarro",
				Emails:    []string{"jorge@esavara.cr"},
				YearStart: "2021",
				YearEnd:   "2026",
			},
		}))
	})

	It("collapses the several identities of one owner into a single range", func() {
		spans, _ := ComputeOwnerSpans(change, []Owner{florent}, nil, "", FakeClock{})

		Expect(spans).To(HaveLen(1))
		Expect(spans[0].YearStart).To(Equal("2018"))
		Expect(spans[0].YearEnd).To(Equal("2019"))
		Expect(spans[0].YearRange()).To(Equal("2018-2019"))
	})

	It("renders a single year when both bounds are the same", func() {
		change.Commits = []vcs.Commit{{Timestamp: year(2021), Email: "jorge@esavara.cr"}}

		spans, _ := ComputeOwnerSpans(change, []Owner{jorge}, []vcs.Window{{}}, "", FakeClock{})

		Expect(spans).To(HaveLen(1))
		Expect(spans[0].YearRange()).To(Equal("2021"))
	})

	It("omits owners without commits in the file", func() {
		spans, _ := ComputeOwnerSpans(change, []Owner{jorge}, nil, "", FakeClock{})

		Expect(spans).To(HaveLen(1))
		Expect(spans[0].Owner).To(Equal("Jorge Javier Araya Navarro"))
	})

	It("ignores commits authored before the owner took property", func() {
		windows, err := windowsOf(2018, 2021)
		Expect(err).To(BeNil())

		spans, _ := ComputeOwnerSpans(change, []Owner{florent, jorge}, windows, "", FakeClock{})

		Expect(spans).To(HaveLen(2))
		Expect(spans[0].YearStart).To(Equal("2018"))
		Expect(spans[0].YearEnd).To(Equal("2019"))
		Expect(spans[1].YearStart).To(Equal("2021"))
		Expect(spans[1].YearEnd).To(Equal("2026"))
	})

	It("tells two authors with the same name apart by their emails", func() {
		twin := Owner{Identifier: "Florent Biville (@fbiville)", Emails: []string{"other@example.com"}, Since: "0000003"}
		twinCommit := vcs.Commit{Timestamp: year(2020), Email: "other@example.com", Author: "Florent Biville"}
		change.Commits = append(change.Commits, twinCommit)

		spans, _ := ComputeOwnerSpans(change, []Owner{florent, twin}, nil, "", FakeClock{})

		Expect(spans).To(HaveLen(2))
		Expect(spans[0].YearEnd).To(Equal("2019"))
		Expect(spans[1].YearStart).To(Equal("2020"))
		Expect(spans[1].YearEnd).To(Equal("2020"))
	})

	It("falls back to the author name when no email matches", func() {
		change.Commits = []vcs.Commit{{Timestamp: year(2020), Email: "unknown@example.com", Author: "Florent Biville"}}

		spans, attribution := ComputeOwnerSpans(change, []Owner{florent}, nil, "", FakeClock{})

		Expect(spans).To(HaveLen(1))
		Expect(spans[0].YearStart).To(Equal("2020"))
		Expect(attribution.Degraded).To(BeTrue())
		Expect(attribution.Reason).To(Equal(AttributionByName))
	})

	It("falls back to the commit dates when no owner declares emails", func() {
		change.Commits = []vcs.Commit{{Timestamp: year(2020), Email: "unknown@example.com", Author: "Unknown"}}
		windows, err := windowsOf(2018, 2019)
		Expect(err).To(BeNil())
		legacyOwners := []Owner{
			{Identifier: "Florent Biville (@fbiville)", Since: "0000001"},
			{Identifier: "Jorge Javier Araya Navarro", Since: "0000002"},
		}

		spans, attribution := ComputeOwnerSpans(change, legacyOwners, windows, "", FakeClock{})

		Expect(spans).To(HaveLen(1))
		Expect(spans[0].Owner).To(Equal("Jorge Javier Araya Navarro"))
		Expect(attribution.Degraded).To(BeTrue())
		Expect(attribution.Reason).To(Equal(AttributionByWindow))
	})

	It("ignores the commits of authors that are not owners", func() {
		change.Commits = []vcs.Commit{{Timestamp: year(2020), Email: "visitor@example.com", Author: "A Visitor"}}

		spans, attribution := ComputeOwnerSpans(change, []Owner{florent, jorge}, nil, "", FakeClock{})

		Expect(spans).To(BeEmpty())
		Expect(attribution.Degraded).To(BeFalse())
	})

	It("falls back to the file dates when it has no history", func() {
		change.Commits = nil

		spans, attribution := ComputeOwnerSpans(change, []Owner{florent, jorge}, nil, "", FakeClock{})

		Expect(spans).To(HaveLen(1))
		Expect(spans[0].YearStart).To(Equal("2018"))
		Expect(spans[0].YearEnd).To(Equal("2026"))
		Expect(attribution.Degraded).To(BeTrue())
		Expect(attribution.Reason).To(Equal(AttributionByHistory))
	})

	It("keeps the earlier year claimed by the existing header of the first owner", func() {
		existingHeader := "Copyright 2015-2019 Florent Biville (@fbiville)"

		spans, _ := ComputeOwnerSpans(change, []Owner{florent, jorge}, nil, existingHeader, FakeClock{})

		Expect(spans[0].YearStart).To(Equal("2015"))
	})

	It("normalizes identifiers", func() {
		Expect(NormalizeIdentifier("Florent Biville (@fbiville)")).To(Equal("Florent Biville"))
		Expect(NormalizeIdentifier("Jorge Javier Araya Navarro")).To(Equal("Jorge Javier Araya Navarro"))
		Expect(NormalizeIdentifier(" (weird)")).To(Equal("(weird)"))
	})
})

// FakeClock is a clock frozen at 1986, for tests.
type FakeClock struct{}

// Now returns the frozen timestamp.
func (FakeClock) Now() time.Time {
	return time.Unix(510278400, 0)
}

// year returns the Unix timestamp of the first day of the given year.
func year(year int) int64 {
	return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC).Unix()
}

// windowsOf builds one property window per given year.
func windowsOf(years ...int) ([]vcs.Window, error) {
	windows := make([]vcs.Window, len(years))
	for index, value := range years {
		windows[index] = vcs.Window{Since: year(value)}
		if index > 0 {
			windows[index-1].Until = year(value)
		}
	}
	return windows, nil
}
