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
	str1x, err := strconv.Unquote(str1)
	if err != nil && !errors.Is(err, strconv.ErrSyntax) {
		return "", fmt.Errorf("str1, error: %v", err)
	}

	str2x, err := strconv.Unquote(str2)
	if err != nil && !errors.Is(err, strconv.ErrSyntax) {
		return "", fmt.Errorf("str2, error: %v", err)
	}

	if str1x != "" {
		str1 = str1x
	}

	if str2x != "" {
		str2 = str2x
	}

	one := strings.Split(str1, "\n")
	two := strings.Split(str2, "\n")
	builder := strings.Builder{}

	hunks := diff.Hunks(one, two, diff.Context(0))
	for _, hunk := range hunks {
		gh := groupDiff(hunk)
		builder.WriteString(groupRange(gh.AboveRange))
		if builder.Len() > 0 {
			builder.WriteString("c")
		}
		builder.WriteString(groupRange(gh.BellowRange))
		if builder.Len() > 0 {
			builder.WriteString("\n")
		}
		for _, a := range gh.Above {
			switch a.Op {
			case diff.Delete:
				fmt.Fprintf(&builder, "<")
				if a.X != "" {
					fmt.Fprintf(&builder, " ")
				}
				fmt.Fprintf(&builder, "%s\n", a.X)
			case diff.Insert:
				fmt.Fprintf(&builder, ">")
				if a.Y != "" {
					fmt.Fprintf(&builder, " ")
				}
				fmt.Fprintf(&builder, "%s\n", a.Y)
			}
		}
		if builder.Len() > 0 {
			builder.WriteString("---\n")
		}
		for _, a := range gh.Bellow {
			switch a.Op {
			case diff.Delete:
				fmt.Fprintf(&builder, "<")
				if a.X != "" {
					fmt.Fprintf(&builder, " ")
				}
				fmt.Fprintf(&builder, "%s\n", a.X)
			case diff.Insert:
				fmt.Fprintf(&builder, ">")
				if a.Y != "" {
					fmt.Fprintf(&builder, " ")
				}
				fmt.Fprintf(&builder, "%s\n", a.Y)
			}
		}
	}

	return builder.String(), nil
}

type diffGroup struct {
	AboveRange  []int
	Above       []diff.Edit[string]
	BellowRange []int
	Bellow      []diff.Edit[string]
}

func groupDiff(h diff.Hunk[string]) diffGroup {
	var diffg diffGroup

	for _, edit := range h.Edits {
		if edit.Op == diff.Match {
			continue
		}

		if edit.X != "" {
			if len(diffg.AboveRange) == 0 || len(diffg.AboveRange) == 1 {
				diffg.AboveRange = append(diffg.AboveRange, edit.PosX)
			} else {
				diffg.AboveRange[1] = edit.PosX
			}
			diffg.Above = append(diffg.Above, edit)
		}

		if edit.Y != "" {
			if len(diffg.BellowRange) == 0 || len(diffg.BellowRange) == 1 {
				diffg.BellowRange = append(diffg.BellowRange, edit.PosY)
			} else {
				diffg.BellowRange[1] = edit.PosY
			}
			diffg.Bellow = append(diffg.Bellow, edit)
		}
	}

	if len(diffg.Above) == 0 {
		diffg.Above = append(diffg.Above, diff.Edit[string]{
			Op:   diff.Delete,
			PosX: 0,
			PosY: -1,
			X:    "",
		})
		diffg.AboveRange = []int{0}
	}

	return diffg
}

func groupRange(r []int) string {
	if len(r) == 2 {
		return fmt.Sprintf("%d,%d", r[0]+1, r[1]+1)
	} else if len(r) == 1 {
		return fmt.Sprintf("%d", r[0]+1)
	}

	return ""
}
