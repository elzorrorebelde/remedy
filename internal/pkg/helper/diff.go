/*
 * Copyright 2018 Florent Biville (@fbiville)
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

package helper

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"znkr.io/diff"
)

// Diff returns the diff between two strings, as produced by the system "diff"
// command. Backslash escapes are expanded as "echo -e" would do.
func Diff(str1, str2 string) (string, error) {
	str1, err := strconv.Unquote(str1)
	if err != nil && !errors.Is(err, strconv.ErrSyntax) {
		return "", fmt.Errorf("str1, error: %v", err)
	}

	str2, err = strconv.Unquote(str2)
	if err != nil && !errors.Is(err, strconv.ErrSyntax) {
		return "", fmt.Errorf("str2, error: %v", err)
	}

	one := strings.Split(str1, "\n")
	two := strings.Split(str2, "\n")
	builder := strings.Builder{}

	hunks := diff.Hunks(one, two)
	for _, hunk := range hunks {
		gh := groupDiff(hunk)
		for _, a := range gh.Above {
			switch a.Op {
			case diff.Delete:
				fmt.Fprintf(&builder, "< %s\n", a.X)
			case diff.Insert:
				fmt.Fprintf(&builder, "> %s\n", a.Y)
			}
		}
		if builder.Len() > 0 {
			builder.WriteString("---\n")
		}
		for _, a := range gh.Below {
			switch a.Op {
			case diff.Delete:
				fmt.Fprintf(&builder, "< %s\n", a.X)
			case diff.Insert:
				fmt.Fprintf(&builder, "> %s\n", a.Y)
			}
		}
	}

	return builder.String(), nil
}

type diffGroup struct {
	Above []diff.Edit[string]
	Below []diff.Edit[string]
}

func groupDiff(h diff.Hunk[string]) diffGroup {
	var diffg diffGroup

	var d *diff.Edit[string]
	for i := 0; i < len(h.Edits); i++ {
		if h.Edits[i].Op == diff.Match {
			continue
		}
		if d == nil {
			d = &h.Edits[i]
			diffg.Above = append(diffg.Above, *d)

			for j := i + 1; j < len(h.Edits); j++ {
				e := h.Edits[j]
				if d.PosX == e.PosY || d.PosY == e.PosX {
					diffg.Below = append(diffg.Below, e)
					i = j + 1
					break
				}
			}
		}
	}

	return diffg
}
