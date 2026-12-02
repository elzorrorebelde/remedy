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
	. "github.com/elzorrorebelde/remedy/internal/pkg/core"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("Versioned header template", func() {

	It("requires a full file scan when no revision is set", func() {
		template := VersionedHeaderTemplate{Revision: ""}

		Expect(template.RequiresFullScan()).To(BeTrue())
	})

	It("requires a full file scan if previous and current contents do not match", func() {
		versioned := VersionedHeaderTemplate{
			Revision: "some-sha",
			Current:  template("current-contents", nil),
			Previous: template("previous-contents", nil),
		}

		Expect(versioned.RequiresFullScan()).To(BeTrue())
	})

	It("requires a full file scan if previous and current data do not match", func() {
		versioned := VersionedHeaderTemplate{
			Revision: "some-sha",
			Current:  template("same-contents", nil),
			Previous: template("same-contents", nil),
		}
		versioned.Current.Data = []OwnerData{{Owner: "foo"}}
		versioned.Previous.Data = []OwnerData{{Owner: "baz"}}

		Expect(versioned.RequiresFullScan()).To(BeTrue())
	})

	It("does not require a full file scan if revision is set and contents+data match", func() {
		versioned := VersionedHeaderTemplate{
			Revision: "some-sha",
			Current:  template("same-contents", nil),
			Previous: template("same-contents", nil),
		}
		versioned.Current.Data = []OwnerData{{Owner: "foo"}}
		versioned.Previous.Data = []OwnerData{{Owner: "foo"}}

		Expect(versioned.RequiresFullScan()).To(BeFalse())
	})

	It("does not require a full file scan when only the owners changed", func() {
		versioned := VersionedHeaderTemplate{
			Revision: "some-sha",
			Current:  template("same-contents", []Owner{{Identifier: "new", Since: "new-sha"}}),
			Previous: template("same-contents", []Owner{{Identifier: "old", Since: "old-sha"}}),
		}

		Expect(versioned.RequiresFullScan()).To(BeFalse())
		Expect(versioned.OwnersChanged()).To(BeTrue(), "the scan starts at the oldest affected owner revision instead")
	})
})
