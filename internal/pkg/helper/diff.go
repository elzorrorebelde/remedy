/*
 * Copyright 2018-2019 Florent Biville (@fbiville)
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
		hasDeletes := hunk.PosX < hunk.EndX
		hasInserts := hunk.PosY < hunk.EndY
		switch {
		case hasDeletes && hasInserts:
			builder.WriteString(lineRange(hunk.PosX+1, hunk.EndX))
			builder.WriteString("c")
			builder.WriteString(lineRange(hunk.PosY+1, hunk.EndY))
			builder.WriteString("\n")
			writeDeletes(&builder, hunk.Edits)
			builder.WriteString("---\n")
			writeInserts(&builder, hunk.Edits)
		case hasDeletes:
			fmt.Fprintf(&builder, "%sd%d\n", lineRange(hunk.PosX+1, hunk.EndX), hunk.PosY)
			writeDeletes(&builder, hunk.Edits)
		case hasInserts:
			fmt.Fprintf(&builder, "%da%s\n", hunk.PosX, lineRange(hunk.PosY+1, hunk.EndY))
			writeInserts(&builder, hunk.Edits)
		}
	}

	return builder.String(), nil
}

func writeDeletes(builder *strings.Builder, edits []diff.Edit[string]) {
	for _, e := range edits {
		if e.Op == diff.Delete {
			fmt.Fprintf(builder, "< %s\n", e.X)
		}
	}
}

func writeInserts(builder *strings.Builder, edits []diff.Edit[string]) {
	for _, e := range edits {
		if e.Op == diff.Insert {
			fmt.Fprintf(builder, "> %s\n", e.Y)
		}
	}
}

// lineRange formats the inclusive, 1-based range of lines a to b.
func lineRange(a, b int) string {
	if a == b {
		return strconv.Itoa(a)
	}

	return fmt.Sprintf("%d,%d", a, b)
}
