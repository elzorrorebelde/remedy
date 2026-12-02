/*
 * Copyright 2019 Florent Biville (@fbiville)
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

package styles

// DashDash writes SQL style line comments.
type DashDash struct {
}

// GetName returns the name the style is registered under.
func (DashDash) GetName() string {
	return "DashDash"
}

// GetOpeningString returns an empty string: this style has no block opening.
func (DashDash) GetOpeningString() string {
	return ""
}

// GetString returns the symbol prepended to every header line.
func (DashDash) GetString() string {
	return "-- "
}

// GetClosingString returns an empty string: this style has no block closing.
func (DashDash) GetClosingString() string {
	return ""
}
