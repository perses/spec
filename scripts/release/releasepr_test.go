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
	"strings"
	"testing"
)

func TestReleaseCommitSubject(t *testing.T) {
	v := Version{Major: 0, Minor: 4, Patch: 0, Pre: preBeta, PreNum: 2}
	tests := []struct {
		subject string
		want    bool
	}{
		{subject: "[IGNORE] Prepare release v0.4.0-beta.2", want: true},
		{subject: "[IGNORE] Prepare release v0.4.0-beta.2 (#142)", want: true},
		{subject: "[IGNORE] Prepare release v0.4.0-beta.20 (#142)", want: false},
		{subject: "[IGNORE] Prepare release v0.4.0-beta.2 and more (#142)", want: false},
		{subject: "Prepare release v0.4.0-beta.2 (#142)", want: false},
		{subject: "Revert \"[IGNORE] Prepare release v0.4.0-beta.2 (#142)\"", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.subject, func(t *testing.T) {
			if got := isReleaseCommitSubject(tt.subject, v); got != tt.want {
				t.Fatalf("isReleaseCommitSubject(%q) = %t, want %t", tt.subject, got, tt.want)
			}
		})
	}
}

func TestCheckCut(t *testing.T) {
	existing := []string{"v0.3.0", "v0.4.0-beta.0", "v0.4.0-beta.1", "garbage"}
	tests := []struct {
		version  string
		allowAll bool
		wantErr  string
	}{
		{version: "0.4.0-beta.2"},
		{version: "0.4.0-rc.0", allowAll: true},
		{version: "0.4.0", allowAll: true},
		{version: "0.4.0-beta.1", allowAll: true, wantErr: "not newer than"},
		{version: "0.5.0-beta.0"},
		{version: "0.4.0-rc.0", wantErr: "only beta versions"},
		{version: "0.4.0", wantErr: "only beta versions"},
		{version: "0.4.0-beta.1", wantErr: "not newer than"},
		{version: "0.4.0-beta.0", wantErr: "not newer than"},
		{version: "0.3.1-beta.0", wantErr: "not newer than"},
		{version: "0.4.0-alpha.0", wantErr: "invalid version"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			_, err := checkCut(tt.version, existing, !tt.allowAll)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("checkCut(%s) = %v", tt.version, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("checkCut(%s) = %v, want an error containing %q", tt.version, err, tt.wantErr)
			}
		})
	}
}

func TestReleaseCutBy(t *testing.T) {
	tests := []struct {
		message string
		want    string
	}{
		{message: "[IGNORE] Prepare release v0.4.0-beta.2\n\nRelease-Cut-By: jgbernalp\n", want: "jgbernalp"},
		{message: "[IGNORE] Prepare release v0.4.0-beta.2\n\nRelease-Cut-By:   Nexucis  \nSigned-off-by: bot", want: "Nexucis"},
		{message: "[IGNORE] Prepare release v0.4.0-beta.2\n\nRelease-Cut-By: a\nRelease-Cut-By: b", want: "b"},
		{message: "[IGNORE] Prepare release v0.4.0-beta.2", want: ""},
		{message: "Release-Cut-By:", want: ""},
	}
	for _, tt := range tests {
		if got := releaseCutBy(tt.message); got != tt.want {
			t.Fatalf("releaseCutBy(%q) = %q, want %q", tt.message, got, tt.want)
		}
	}
}

func TestParseCollaboratorPermission(t *testing.T) {
	tests := []struct {
		json    string
		want    string
		wantErr bool
	}{
		{json: `{"permission": "admin", "role_name": "admin"}`, want: "admin"},
		{json: `{"permission": "write", "role_name": "maintain"}`, want: "write"},
		{json: `{"permission": "read", "role_name": "triage"}`, want: "read"},
		{json: `{"permission": "none"}`, want: "none"},
		{json: `not json`, wantErr: true},
	}
	for _, tt := range tests {
		got, err := parseCollaboratorPermission([]byte(tt.json))
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Fatalf("parseCollaboratorPermission(%s) = %q, %v", tt.json, got, err)
		}
	}
}

func TestEvaluateReleaseReview(t *testing.T) {
	const head = "abc123"
	releasePR := reviewInput{
		Event:          "pull_request",
		Title:          "[IGNORE] Prepare release v0.4.0-beta.2",
		HeadSHA:        head,
		CommitMessages: []string{"[IGNORE] Prepare release v0.4.0-beta.2\n\nRelease-Cut-By: alice\n"},
	}
	with := func(reviews ...review) reviewInput {
		in := releasePR
		in.Reviews = reviews
		in.Permissions = map[string]string{"alice": "admin", "bob": "write", "carol": "maintain", "eve": "read", "mallory": "none"}
		return in
	}
	// withCommits adds commits after the cut commit.
	withCommits := func(commits []string, reviews ...review) reviewInput {
		in := with(reviews...)
		in.CommitMessages = append(append([]string{}, releasePR.CommitMessages...), commits...)
		return in
	}
	tests := []struct {
		name     string
		in       reviewInput
		wantPass bool
		wantMsg  string
	}{
		{name: "merge group", in: reviewInput{Event: "merge_group"}, wantPass: true, wantMsg: "merge queue"},
		{name: "ordinary PR", in: reviewInput{Event: "pull_request", Title: "[FEATURE] Something"}, wantPass: true, wantMsg: "not a release PR"},
		{name: "release PR without trailer", in: reviewInput{Event: "pull_request", Title: releasePR.Title, HeadSHA: head, CommitMessages: []string{"no trailer"}}, wantMsg: "Release-Cut-By"},
		{name: "no review", in: with(), wantMsg: "write access other than @alice"},
		{name: "cut author approves", in: with(review{User: "alice", State: "APPROVED", CommitID: head}), wantMsg: "write access other than @alice"},
		{name: "cut author approves, other case", in: with(review{User: "Alice", State: "APPROVED", CommitID: head}), wantMsg: "needs an approval"},
		{name: "second maintainer approves", in: with(review{User: "bob", State: "APPROVED", CommitID: head}), wantPass: true, wantMsg: "@bob"},
		{name: "approval of an older commit", in: with(review{User: "bob", State: "APPROVED", CommitID: "old"}), wantMsg: "needs an approval"},
		{name: "approval then changes requested", in: with(
			review{User: "bob", State: "APPROVED", CommitID: head},
			review{User: "bob", State: "CHANGES_REQUESTED", CommitID: head},
		), wantMsg: "needs an approval"},
		{name: "approval then comment", in: with(
			review{User: "bob", State: "APPROVED", CommitID: head},
			review{User: "bob", State: "COMMENTED", CommitID: head},
		), wantPass: true},
		{name: "approval dismissed", in: with(
			review{User: "bob", State: "APPROVED", CommitID: head},
			review{User: "bob", State: "DISMISSED", CommitID: head},
		), wantMsg: "needs an approval"},
		{name: "approval from a maintainer with the Maintain role", in: with(review{User: "carol", State: "APPROVED", CommitID: head}), wantPass: true, wantMsg: "@carol"},
		{name: "approval from a user with read permission", in: with(review{User: "eve", State: "APPROVED", CommitID: head}), wantMsg: "write access"},
		{name: "approval from a user without access", in: with(review{User: "mallory", State: "APPROVED", CommitID: head}), wantMsg: "write access"},
		{name: "approval from a user whose permission is unknown", in: with(review{User: "trent", State: "APPROVED", CommitID: head}), wantMsg: "write access"},
		{name: "fixup commit without trailer", in: withCommits([]string{"fix the version (no trailer)"}, review{User: "bob", State: "APPROVED", CommitID: head}), wantPass: true, wantMsg: "@bob"},
		{name: "fixup commit naming someone else does not clear the cut author", in: withCommits([]string{"fix\n\nRelease-Cut-By: bob\n"}, review{User: "alice", State: "APPROVED", CommitID: head}), wantMsg: "@alice"},
		{name: "cut re-run by another maintainer excludes both", in: withCommits([]string{"[IGNORE] Prepare release v0.4.0-beta.2\n\nRelease-Cut-By: bob\n"}, review{User: "bob", State: "APPROVED", CommitID: head}), wantMsg: "needs an approval"},
		{name: "outside approval does not hide a maintainer approval", in: with(
			review{User: "eve", State: "APPROVED", CommitID: head},
			review{User: "bob", State: "APPROVED", CommitID: head},
		), wantPass: true, wantMsg: "@bob"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pass, msg := evaluateReleaseReview(tt.in)
			if pass != tt.wantPass || !strings.Contains(msg, tt.wantMsg) {
				t.Fatalf("evaluateReleaseReview = %t, %q; want %t and a message containing %q", pass, msg, tt.wantPass, tt.wantMsg)
			}
		})
	}
}
