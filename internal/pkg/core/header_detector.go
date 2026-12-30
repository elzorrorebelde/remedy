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

package core

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	// horizontalSpace matches any horizontal whitespace a formatter may insert
	horizontalSpace = `[\t\v\f\r ]`
	// trailingNoise matches punctuation a formatter may add or remove at the end
	// of a line
	trailingNoise = `[,.;:?!\t\v\f\r ]*`
)

// ComputeHeaderDetectionRegex builds a single regexp matching any commented
// rendering of the given header lines. Formatting noise is tolerated and every
// template field ({{.Foo}}) matches any value, which makes the regexp usable to
// detect the header written by a previous execution of remedy.
func ComputeHeaderDetectionRegex(lines []string) string {
	return ComputeHeaderDetectionRegexWithLoop(lines, -1, -1)
}

// ComputeHeaderDetectionRegexWithLoop builds a single regexp matching any
// commented rendering of the given header lines, where the lines in the half-open
// range [from, to) may be rendered any number of times, including zero. That is
// what a loop over the owners of the project does: every file lists only the
// owners which have commits in it.
func ComputeHeaderDetectionRegexWithLoop(lines []string, from int, to int) string {
	styles := extractValues(SupportedStyleCatalog())
	fragments := make([]string, 0, len(lines))
	repeated := ""
	insertAt := -1
	for index, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fragment := MatchingLine(line, styles)
		if from >= 0 && index >= from && index < to {
			if insertAt < 0 {
				insertAt = len(fragments)
			}
			repeated += fragment
			continue
		}
		fragments = append(fragments, fragment)
	}
	if repeated != "" {
		if insertAt < 0 {
			insertAt = 0
		}
		withGroup := make([]string, 0, len(fragments)+1)
		withGroup = append(withGroup, fragments[:insertAt]...)
		withGroup = append(withGroup, "(?:"+repeated+")*")
		withGroup = append(withGroup, fragments[insertAt:]...)
		fragments = withGroup
	}
	return Flags() +
		OpeningLine(styles) +
		commentedEmptyLine(styles) +
		strings.Join(fragments, commentedEmptyLine(styles)) +
		commentedEmptyLine(styles) +
		ClosingLine(styles)
}

// Flags returns the regexp flags applied to the whole detection pattern.
// Matching is deliberately case-insensitive: a formatter or an editor may change
// the case of a header line without changing its meaning.
//
// Visible for testing.
func Flags() string {
	return "(?i)"
}

// OpeningLine returns the optional regexp fragment matching the line that opens
// a block comment (for example "/*" or "<!--"), for the styles that have one.
//
// Visible for testing.
func OpeningLine(styles []CommentStyle) string {
	opening := combineRegexes(styles, func(style CommentStyle) string { return style.GetOpeningString() })
	return fmt.Sprintf(`(%s*%s%s*\n)?`, horizontalSpace, opening, horizontalSpace)
}

// MatchingLine returns the regexp fragment matching one commented header line.
// It tolerates missing or extra decoration spaces, optional punctuation and
// trailing noise.
//
// Visible for testing.
func MatchingLine(line string, styles []CommentStyle) string {
	prefixes := combineRegexes(styles, func(style CommentStyle) string { return style.GetString() })
	return fmt.Sprintf(`%s*%s?%s*%s%s\n?`, horizontalSpace, prefixes, horizontalSpace, linePattern(line), trailingNoise)
}

// ClosingLine returns the optional regexp fragment matching the line that
// closes a block comment (for example "*/" or "-->"), for the styles that have
// one.
//
// Visible for testing.
func ClosingLine(styles []CommentStyle) string {
	closing := combineRegexes(styles, func(style CommentStyle) string { return style.GetClosingString() })
	return fmt.Sprintf(`(?:%s*%s%s*)?`, horizontalSpace, closing, horizontalSpace)
}

// commentedEmptyLine returns the regexp fragment matching any number of empty
// lines, either blank or reduced to a comment symbol (for example " *" or
// "#"). Formatters and manual edits insert or remove such lines freely, and
// they may also leave trailing horizontal whitespace after the comment symbol.
func commentedEmptyLine(styles []CommentStyle) string {
	prefixes := combineRegexes(styles, func(style CommentStyle) string { return style.GetString() })
	return fmt.Sprintf(`(?:%s*%s?%s*\n)*`, horizontalSpace, prefixes, horizontalSpace)
}

// linePattern turns one header line into a regex fragment:
//   - a template field ({{.Foo}}) becomes a hole matching any text on the line
//   - punctuation a formatter may touch becomes an optional character
//   - a run of horizontal whitespace becomes one-or-more whitespace characters
//   - everything else is matched literally
func linePattern(line string) string {
	result := strings.Builder{}
	for i := 0; i < len(line); {
		switch {
		case strings.HasPrefix(line[i:], "{{"):
			end := strings.Index(line[i:], "}}")
			if end == -1 {
				result.WriteString(quote(line[i:]))
				i = len(line)
				continue
			}
			result.WriteString(`.*`)
			i += end + len("}}")
		case isHorizontalSpace(line[i]):
			for i < len(line) && isHorizontalSpace(line[i]) {
				i++
			}
			result.WriteString(horizontalSpace + `+`)
		case isLoosePunctuation(line, i):
			result.WriteString(`.?`)
			i++
		default:
			start := i
			for i < len(line) && !startsSpecial(line, i) {
				i++
			}
			result.WriteString(quote(line[start:i]))
		}
	}
	return result.String()
}

// startsSpecial reports whether the byte at index i opens a template field, a
// run of horizontal whitespace or loose punctuation, that is, something
// linePattern must translate instead of quoting literally.
func startsSpecial(line string, i int) bool {
	return strings.HasPrefix(line[i:], "{{") ||
		isHorizontalSpace(line[i]) ||
		isLoosePunctuation(line, i)
}

// isHorizontalSpace reports whether char is a horizontal whitespace byte.
func isHorizontalSpace(char byte) bool {
	return char == '\t' || char == '\v' || char == '\f' || char == '\r' || char == ' '
}

// isLoosePunctuation reports whether the byte at index i may be added to or
// removed from a line by a formatter, which makes it optional in the pattern.
func isLoosePunctuation(line string, i int) bool {
	switch line[i] {
	case ',', ';', ':', '?', '!':
		return true
	case '.':
		// a dot is sentence punctuation at the end of the line or right before a
		// space; any other dot belongs to a version number or a template value.
		return i == len(line)-1 || line[i+1] == ' '
	}
	return false
}

// quote escapes a literal so that it cannot be interpreted as regexp syntax.
func quote(literal string) string {
	return regexp.QuoteMeta(literal)
}

// combineRegexes builds one alternation from the styles' non-empty symbols,
// dropping duplicates (SlashStar and SlashStarStar share the same line prefix).
func combineRegexes(styles []CommentStyle, getLine func(CommentStyle) string) string {
	seen := make(map[string]bool, len(styles))
	alternatives := make([]string, 0, len(styles))
	for _, style := range styles {
		symbol := getLine(style)
		if symbol == "" {
			continue
		}
		// spaces inside a comment symbol may be formatted away
		regex := strings.ReplaceAll(quote(symbol), " ", " ?")
		if !seen[regex] {
			seen[regex] = true
			alternatives = append(alternatives, regex)
		}
	}
	return fmt.Sprintf("(?:%s)", strings.Join(alternatives, "|"))
}

// extractValues returns the comment styles sorted by name, so that the
// generated pattern does not depend on map iteration order.
func extractValues(commentStyles map[string]CommentStyle) []CommentStyle {
	result := make([]CommentStyle, len(commentStyles))
	i := 0
	for _, v := range commentStyles {
		result[i] = v
		i++
	}
	sort.SliceStable(result, CommentStyleSorter(result))
	return result
}
