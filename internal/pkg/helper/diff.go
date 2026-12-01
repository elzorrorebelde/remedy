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
	if err == nil {
		str1 = str1x
	} else if !errors.Is(err, strconv.ErrSyntax) {
		return "", fmt.Errorf("str1, error: %v", err)
	}

	str2x, err := strconv.Unquote(str2)
	if err == nil {
		str2 = str2x
	} else if !errors.Is(err, strconv.ErrSyntax) {
		return "", fmt.Errorf("str2, error: %v", err)
	}

	one := strings.Split(str1, "\n")
	two := strings.Split(str2, "\n")
	builder := strings.Builder{}

	hunks := diff.Hunks(one, two, diff.Context(0))
	for _, hunk := range hunks {
		gh := groupDiff(hunk)
		hasDeletes := len(gh.Above) > 0
		hasInserts := len(gh.Bellow) > 0
		switch {
		case hasDeletes && hasInserts:
			builder.WriteString(changeRange(gh.AboveRange))
			builder.WriteString("c")
			builder.WriteString(changeRange(gh.BellowRange))
			if builder.Len() > 0 {
				builder.WriteString("\n")
			}
			for _, a := range gh.Above {
				switch a.Op {
				case diff.Delete:
					fmt.Fprintf(&builder, "< %s\n", a.X)
				}
			}

			builder.WriteString("---\n")

			for _, a := range gh.Bellow {
				switch a.Op {
				case diff.Insert:
					fmt.Fprintf(&builder, "> %s\n", a.Y)
				}
			}
		case hasDeletes:
			fmt.Fprintf(&builder, "%sd%d\n", generalRange(hunk.PosX+1, hunk.EndX), hunk.PosY)
			for _, e := range gh.Above {
				fmt.Fprintf(&builder, "< %s\n", e.X)
			}
		case hasInserts:
			fmt.Fprintf(&builder, "%da%s\n", hunk.PosX, generalRange(hunk.PosY+1, hunk.EndY))
			for _, e := range gh.Bellow {
				fmt.Fprintf(&builder, "> %s\n", e.Y)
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
		switch edit.Op {
		case diff.Delete:
			diffg.AboveRange = grow(diffg.AboveRange, edit.PosX)
			diffg.Above = append(diffg.Above, edit)
		case diff.Insert:
			diffg.BellowRange = grow(diffg.BellowRange, edit.PosY)
			diffg.Bellow = append(diffg.Bellow, edit)
		}
	}

	return diffg
}

func changeRange(r []int) string {
	if len(r) == 2 {
		return fmt.Sprintf("%d,%d", r[0]+1, r[1]+1)
	} else if len(r) == 1 {
		return fmt.Sprintf("%d", r[0]+1)
	}

	return ""
}

func generalRange(a, b int) string {
	if a == b {
		return strconv.Itoa(a)
	}

	return fmt.Sprintf("%d,%d", a, b)
}

func grow(l []int, d int) []int {
	if len(l) == 2 {
		l[1] = d
		return l
	}

	return append(l, d)
}
