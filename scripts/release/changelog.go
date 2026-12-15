// Copyright The Perses Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// This file generates the release notes from the git history, with the conventions of the Perses repositories: a PR
// title carries its category between brackets ([FEATURE], [BUGFIX]...), [IGNORE] leaves it out, and housekeeping
// commits (merges, old release commits, dependency bumps) are left out unless they are categorized. It follows
// perses/scripts/pkg/changelog and the order documented in perses/RELEASE.md, with three differences: the previous
// release is found by version order instead of `git describe` (which can return a tag of another series), only the
// first-parent history of the release is read, and [SECURITY] is a category. As in perses/CHANGELOG.md, a beta or a
// release candidate lists the changes since the previous tag, and a final release lists every change of its series,
// since the previous final release.

// categories lists the known categories, in the order they appear in the release notes (see perses/RELEASE.md).
var categories = []string{"SECURITY", "FEATURE", "ENHANCEMENT", "BUGFIX", "BREAKINGCHANGE", "DOC"}

// ignoreCategory leaves an entry out of the release notes. The release PR itself is one of them.
const ignoreCategory = "IGNORE"

// housekeepingPrefixes are the uncategorized entries left out of the release notes.
var housekeepingPrefixes = []string{"merge branch", "merge pull request", "release", "prepare release", "sync release", "bump"}

var bracketRegexp = regexp.MustCompile(`\[([^\[\]]+)\]`)

// parseEntry reads a commit subject. It returns the category ("" when uncategorized) and the message without the
// category, or kept=false when the entry is left out of the release notes.
func parseEntry(subject string) (string, string, bool) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return "", "", false
	}
	for _, m := range bracketRegexp.FindAllStringSubmatchIndex(subject, -1) {
		category := strings.ToUpper(strings.TrimSpace(subject[m[2]:m[3]]))
		if category == ignoreCategory {
			return "", "", false
		}
		if slices.Contains(categories, category) {
			message := strings.Join(strings.Fields(subject[:m[0]]+" "+subject[m[1]:]), " ")
			return category, message, true
		}
	}
	lower := strings.ToLower(subject)
	for _, prefix := range housekeepingPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return "", "", false
		}
	}
	return "", subject, true
}

// formatNotes formats the release notes from the commit subjects, oldest first. Entries are grouped by category, and
// uncategorized entries are listed last so that the release shepherd can review them. With squash merges, each subject
// is a PR title ending with (#<number>), which GitHub links in a release body.
func formatNotes(subjects []string, repo string, previousTag string, tag string) string {
	byCategory := map[string][]string{}
	var uncategorized []string
	for _, subject := range subjects {
		category, message, kept := parseEntry(subject)
		switch {
		case !kept:
		case category == "":
			uncategorized = append(uncategorized, message)
		default:
			byCategory[category] = append(byCategory[category], message)
		}
	}
	var b strings.Builder
	for _, category := range categories {
		for _, message := range byCategory[category] {
			fmt.Fprintf(&b, "- [%s] %s\n", category, message)
		}
	}
	if len(uncategorized) > 0 {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString("Uncategorized:\n\n")
		for _, message := range uncategorized {
			fmt.Fprintf(&b, "- %s\n", message)
		}
	}
	if b.Len() == 0 {
		b.WriteString("No user-facing change.\n")
	}
	if previousTag == "" {
		fmt.Fprintf(&b, "\n**Full Changelog**: https://github.com/%s/commits/%s\n", repo, tag)
	} else {
		fmt.Fprintf(&b, "\n**Full Changelog**: https://github.com/%s/compare/%s...%s\n", repo, previousTag, tag)
	}
	return b.String()
}

// releaseNotes returns the release notes of v released at commit, read from the first-parent history: the changes since
// the previous tag for a beta or a release candidate, since the previous final release for a final release. It only
// reads the local git history, so the release PR preview and the GitHub release use the same notes.
func releaseNotes(v Version, commit string, repo string) (string, error) {
	allTags, err := tags()
	if err != nil {
		return "", err
	}
	previous := PreviousTag(v, allTags)
	if !v.IsPrerelease() {
		previous = PreviousFinalTag(v, allTags)
	}
	revisions := commit
	if previous != "" {
		revisions = previous + ".." + commit
	}
	out, err := git("log", "--first-parent", "--format=%s", revisions)
	if err != nil {
		return "", err
	}
	subjects := strings.Split(out, "\n")
	slices.Reverse(subjects)
	return formatNotes(subjects, repo, previous, v.Tag()), nil
}
