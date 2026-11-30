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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Diff returns the diff between two strings, as produced by the system "diff"
// command. Backslash escapes are expanded as "echo -e" would do.
func Diff(str1, str2 string) (string, error) {
	directory, err := os.MkdirTemp("", "remedy-diff-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(directory)

	paths := make([]string, 2)
	for i, contents := range []string{str1, str2} {
		paths[i] = filepath.Join(directory, []string{"left", "right"}[i])
		if err := os.WriteFile(paths[i], []byte(expandEscapes(contents)), 0600); err != nil {
			return "", err
		}
	}

	output, err := exec.Command("diff", paths[0], paths[1]).Output()
	if err != nil {
		// diff exits with status 1 when the inputs differ, which is not an error
		if _, isExitError := err.(*exec.ExitError); !isExitError {
			return "", err
		}
	}
	return string(output), nil
}

// expandEscapes expands the backslash escapes that "echo -e" understands.
func expandEscapes(contents string) string {
	return strings.NewReplacer(
		`\n`, "\n",
		`\t`, "\t",
		`\r`, "\r",
		`\\`, `\`,
	).Replace(contents)
}
