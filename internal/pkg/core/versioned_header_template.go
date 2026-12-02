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

package core

import (
	"reflect"

	"github.com/elzorrorebelde/remedy/internal/pkg/helper"
)

type VersionedHeaderTemplate struct {
	Current  *HeaderTemplate
	Previous *HeaderTemplate
	Revision string
}

// RequiresFullScan reports whether the previous execution cannot be trusted: it
// either has no revision, different header lines or different template data.
func (t VersionedHeaderTemplate) RequiresFullScan() bool {
	return t.Revision == "" ||
		!helper.SliceEqual(t.Current.Lines, t.Previous.Lines) ||
		!reflect.DeepEqual(t.Current.Data, t.Previous.Data)
}

// OwnersChanged reports whether the declared owners differ from the previous
// execution. That shifts the copyright years attributed to every file, because
// inserting an owner in the middle of the list shortens the property window of
// the previous ones.
func (t VersionedHeaderTemplate) OwnersChanged() bool {
	return !reflect.DeepEqual(t.Current.Owners, t.Previous.Owners)
}
