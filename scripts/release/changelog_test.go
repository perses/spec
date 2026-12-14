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
	"testing"
)

func TestParseEntry(t *testing.T) {
	tests := []struct {
		name         string
		subject      string
		wantCategory string
		wantMessage  string
		wantKept     bool
	}{
		{name: "feature", subject: "[FEATURE] Add tabs (#139)", wantCategory: "FEATURE", wantMessage: "Add tabs (#139)", wantKept: true},
		{name: "enhancement", subject: "[ENHANCEMENT] Faster proxy (#10)", wantCategory: "ENHANCEMENT", wantMessage: "Faster proxy (#10)", wantKept: true},
		{name: "bugfix", subject: "[BUGFIX] Reject grid items (#140)", wantCategory: "BUGFIX", wantMessage: "Reject grid items (#140)", wantKept: true},
		{name: "breaking change", subject: "[BREAKINGCHANGE] Reshape tabs (#139)", wantCategory: "BREAKINGCHANGE", wantMessage: "Reshape tabs (#139)", wantKept: true},
		{name: "security", subject: "[SECURITY] Validate proxy targets (#4518)", wantCategory: "SECURITY", wantMessage: "Validate proxy targets (#4518)", wantKept: true},
		{name: "doc", subject: "[DOC] Document links (#138)", wantCategory: "DOC", wantMessage: "Document links (#138)", wantKept: true},
		{name: "case insensitive", subject: "[BugFix] commit message", wantCategory: "BUGFIX", wantMessage: "commit message", wantKept: true},
		{name: "category at the end", subject: "legend.position now required [BreakingChange] (#848)", wantCategory: "BREAKINGCHANGE", wantMessage: "legend.position now required (#848)", wantKept: true},
		{name: "ignore", subject: "[IGNORE] Prepare release v0.4.0-beta.2 (#142)"},
		{name: "ignore, other case", subject: "[ignore] CI only (#137)"},
		{name: "merge pull request", subject: "Merge pull request #843 from perses/release/v0.20"},
		{name: "merge branch", subject: "Merge branch 'main' into release/v0.20"},
		{name: "old release commit", subject: "Release v0.4.0-beta.1 (#136)"},
		{name: "release PR without category", subject: "Prepare release v0.3.0 (#122)"},
		{name: "sync release", subject: "Sync release v0.20 into main (#850)"},
		{name: "dependency bump", subject: "Bump the npm group across 1 directory with 5 updates (#135)"},
		{name: "unknown", subject: "Move the CUE module to the language version v0.18.0 (#141)", wantMessage: "Move the CUE module to the language version v0.18.0 (#141)", wantKept: true},
		{name: "unknown bracket", subject: "Fix [object Object] in the editor (#12)", wantMessage: "Fix [object Object] in the editor (#12)", wantKept: true},
		{name: "categorized bump is kept", subject: "[ENHANCEMENT] Bump CUE to v0.18.0 (#141)", wantCategory: "ENHANCEMENT", wantMessage: "Bump CUE to v0.18.0 (#141)", wantKept: true},
		{name: "empty", subject: "   "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			category, message, kept := parseEntry(tt.subject)
			if category != tt.wantCategory || message != tt.wantMessage || kept != tt.wantKept {
				t.Fatalf("parseEntry(%q) = %q, %q, %t; want %q, %q, %t",
					tt.subject, category, message, kept, tt.wantCategory, tt.wantMessage, tt.wantKept)
			}
		})
	}
}

func TestFormatNotes(t *testing.T) {
	subjects := []string{
		"[IGNORE] Prepare release v0.4.0-beta.2 (#142)",
		"[BUGFIX] Document that both link kinds copy every current variable (#138)",
		"Bump the npm group across 1 directory with 5 updates (#135)",
		"[BUGFIX] Reject grid items with a non-positive size (#140)",
		"[FEATURE] Add placement to links (#134)",
		"Move the CUE module to the language version v0.18.0 (#141)",
		"[BREAKINGCHANGE] Adjust Tab layout (#139)",
		"[SECURITY] Validate names (#133)",
		"[DOC] Explain tabs (#137)",
		"[ENHANCEMENT] Faster validation (#132)",
	}
	got := formatNotes(subjects, "perses/spec", "v0.4.0-beta.1", "v0.4.0-beta.2")
	want := `- [SECURITY] Validate names (#133)
- [FEATURE] Add placement to links (#134)
- [ENHANCEMENT] Faster validation (#132)
- [BUGFIX] Document that both link kinds copy every current variable (#138)
- [BUGFIX] Reject grid items with a non-positive size (#140)
- [BREAKINGCHANGE] Adjust Tab layout (#139)
- [DOC] Explain tabs (#137)

Uncategorized:

- Move the CUE module to the language version v0.18.0 (#141)

**Full Changelog**: https://github.com/perses/spec/compare/v0.4.0-beta.1...v0.4.0-beta.2
`
	if got != want {
		t.Fatalf("formatNotes =\n%s\nwant\n%s", got, want)
	}
}

func TestFormatNotesWithoutChangesOrPreviousTag(t *testing.T) {
	got := formatNotes([]string{"[IGNORE] Prepare release v0.1.0 (#1)", "Bump x from 1 to 2 (#2)"}, "perses/spec", "", "v0.1.0")
	want := `No user-facing change.

**Full Changelog**: https://github.com/perses/spec/commits/v0.1.0
`
	if got != want {
		t.Fatalf("formatNotes =\n%s\nwant\n%s", got, want)
	}
}

func TestReleaseNotes(t *testing.T) {
	commit := newTestRepo(t)
	beta1 := commit("0.4.0-beta.1", "[IGNORE] Prepare release v0.4.0-beta.1 (#1)")
	mustGit(t, "tag", "v0.4.0-beta.1", beta1)
	commit("0.4.0-beta.1", "[BUGFIX] Something broken (#2)")
	commit("0.4.0-beta.1", "[IGNORE] CI only (#3)")
	commit("0.4.0-beta.1", "[FEATURE] Something new (#4)")
	head := commit("0.4.0-beta.2", "[IGNORE] Prepare release v0.4.0-beta.2 (#5)")

	got, err := releaseNotes(mustParse(t, "0.4.0-beta.2"), head, "perses/spec")
	if err != nil {
		t.Fatal(err)
	}
	want := `- [FEATURE] Something new (#4)
- [BUGFIX] Something broken (#2)

**Full Changelog**: https://github.com/perses/spec/compare/v0.4.0-beta.1...v0.4.0-beta.2
`
	if got != want {
		t.Fatalf("releaseNotes =\n%s\nwant\n%s", got, want)
	}
}

func TestReleaseNotesOfAFinalRelease(t *testing.T) {
	commit := newTestRepo(t)
	mustGit(t, "tag", "v0.3.0", commit("0.3.0", "[IGNORE] Prepare release v0.3.0 (#1)"))
	commit("0.3.0", "[FEATURE] First feature of the series (#2)")
	mustGit(t, "tag", "v0.4.0-beta.0", commit("0.4.0-beta.0", "[IGNORE] Prepare release v0.4.0-beta.0 (#3)"))
	commit("0.4.0-beta.0", "[BUGFIX] Fix found in the beta (#4)")
	mustGit(t, "tag", "v0.4.0-rc.0", commit("0.4.0-rc.0", "[IGNORE] Prepare release v0.4.0-rc.0 (#5)"))
	commit("0.4.0-rc.0", "[BUGFIX] Fix found in the rc (#6)")
	head := commit("0.4.0", "[IGNORE] Prepare release v0.4.0 (#7)")

	t.Run("a final release covers the whole series", func(t *testing.T) {
		got, err := releaseNotes(mustParse(t, "0.4.0"), head, "perses/spec")
		if err != nil {
			t.Fatal(err)
		}
		want := `- [FEATURE] First feature of the series (#2)
- [BUGFIX] Fix found in the beta (#4)
- [BUGFIX] Fix found in the rc (#6)

**Full Changelog**: https://github.com/perses/spec/compare/v0.3.0...v0.4.0
`
		if got != want {
			t.Fatalf("releaseNotes =\n%s\nwant\n%s", got, want)
		}
	})

	t.Run("a prerelease covers the changes since the previous tag", func(t *testing.T) {
		got, err := releaseNotes(mustParse(t, "0.4.0-rc.1"), head, "perses/spec")
		if err != nil {
			t.Fatal(err)
		}
		want := `- [BUGFIX] Fix found in the rc (#6)

**Full Changelog**: https://github.com/perses/spec/compare/v0.4.0-rc.0...v0.4.0-rc.1
`
		if got != want {
			t.Fatalf("releaseNotes =\n%s\nwant\n%s", got, want)
		}
	})
}
