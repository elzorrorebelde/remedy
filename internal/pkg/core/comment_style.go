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
	"log"
	"strings"

	styles "github.com/elzorrorebelde/remedy/internal/pkg/core/comment_styles"
)

// CommentStyle describes how a file format delimits comments.
type CommentStyle interface {
	// GetName returns the name the style is registered under.
	GetName() string
	// GetOpeningString returns the line opening a block comment, or an empty
	// string for line comment styles.
	GetOpeningString() string
	// GetString returns the symbol prepended to every header line.
	GetString() string
	// GetClosingString returns the line closing a block comment, or an empty
	// string for line comment styles.
	GetClosingString() string
}

// CommentStyleSorter returns a less function ordering comment styles by name.
func CommentStyleSorter(styles []CommentStyle) func(i, j int) bool {
	return func(i, j int) bool {
		return styles[i].GetName() < styles[j].GetName()
	}
}

// SupportedStyleCatalog returns the supported comment styles indexed by name.
func SupportedStyleCatalog() map[string]CommentStyle {
	commentStyles := SupportedStyles()
	result := make(map[string]CommentStyle, len(commentStyles))
	for _, style := range commentStyles {
		result[style.GetName()] = style
	}
	return result
}

// SupportedStyles returns one value of every supported comment style.
func SupportedStyles() []CommentStyle {
	return []CommentStyle{
		styles.SlashStar{},
		styles.SlashSlash{},
		styles.Hash{},
		styles.DashDash{},
		styles.SemiColon{},
		styles.Rem{},
		styles.SlashStarStar{},
		styles.Xml{},
		styles.SingleQuote{},
	}
}

// ParseCommentStyle resolves a comment style name case-insensitively and exits
// the program when the name is unknown.
func ParseCommentStyle(name string) CommentStyle {
	commentStyles := SupportedStyleCatalog()
	for styleName, style := range commentStyles {
		if strings.EqualFold(styleName, name) {
			return style
		}
	}
	log.Fatal("remedy configuration error, unexpected comment style\n\tmust be one of: " +
		strings.Join(extractKeys(commentStyles), ","))
	return nil
}

// ApplyComments decorates the given header lines with the comment symbols of
// the style, adding the opening and closing lines when the style has them.
func ApplyComments(lines []string, style CommentStyle) ([]string, error) {
	result := make([]string, 0)
	if openingLine := style.GetOpeningString(); openingLine != "" {
		result = append(result, openingLine)
	}
	for _, line := range lines {
		result = append(result, prependLine(style, line))
	}
	if closingLine := style.GetClosingString(); closingLine != "" {
		result = append(result, closingLine)
	}
	return result, nil
}

// prependLine prefixes one header line with the comment symbol of the style.
// Empty and whitespace-only lines keep only the symbol, trimmed from its
// trailing spaces.
func prependLine(style CommentStyle, line string) string {
	comment := style.GetString()
	if strings.TrimSpace(line) == "" {
		return strings.TrimRight(comment, " ")
	}
	return comment + line
}

// trimTrailingWhitespace removes trailing spaces and tabs from every line of
// the given content, preserving line breaks.
func trimTrailingWhitespace(content string) string {
	lines := strings.Split(content, "\n")
	return strings.Join(trimTrailingWhitespaceLines(lines), "\n")
}

// trimTrailingWhitespaceLines removes trailing spaces and tabs from every line
// of the given slice.
func trimTrailingWhitespaceLines(lines []string) []string {
	trimmed := make([]string, len(lines))
	for i, line := range lines {
		trimmed[i] = strings.TrimRight(line, " \t")
	}
	return trimmed
}

// extractKeys returns the names of the given comment styles.
func extractKeys(myMap map[string]CommentStyle) []string {
	keys := make([]string, len(myMap))
	i := 0
	for k := range myMap {
		keys[i] = k
		i++
	}
	return keys
}
