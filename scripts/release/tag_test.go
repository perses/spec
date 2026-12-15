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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyCommit(t *testing.T) {
	commit := newTestRepo(t)
	beta1 := commit("0.4.0-beta.1", "[IGNORE] Prepare release v0.4.0-beta.1 (#1)")
	beta2 := commit("0.4.0-beta.2", "[IGNORE] Prepare release v0.4.0-beta.2 (#2)")
	mustGit(t, "update-ref", "refs/remotes/origin/main", beta2)
	mustGit(t, "checkout", "--quiet", "-b", "side", beta1)
	sideBeta := commit("0.4.0-beta.3", "[IGNORE] Prepare release v0.4.0-beta.3 (#3)")
	rc := commit("0.4.0-rc.0", "[IGNORE] Prepare release v0.4.0-rc.0 (#4)")

	tests := []struct {
		name    string
		version string
		commit  string
		wantErr string
	}{
		{name: "beta on main", version: "0.4.0-beta.2", commit: beta2},
		{name: "older beta on main", version: "0.4.0-beta.1", commit: beta1},
		{name: "beta not on main", version: "0.4.0-beta.3", commit: sideBeta, wantErr: "is not on origin/main"},
		{name: "rc without release branch", version: "0.4.0-rc.0", commit: rc, wantErr: "origin/release/v0.4 not found"},
		{name: "version files mismatch", version: "0.4.0-beta.2", commit: beta1, wantErr: `version is "0.4.0-beta.1", expected "0.4.0-beta.2"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := verifyCommit(specFiles(t), mustParse(t, tt.version), tt.commit, "origin")
			if tt.wantErr == "" {
				if len(errs) != 0 {
					t.Fatalf("verifyCommit reported %v", errs)
				}
				return
			}
			if !containsError(errs, tt.wantErr) {
				t.Fatalf("verifyCommit = %v, want an error containing %q", errs, tt.wantErr)
			}
		})
	}

	t.Run("rc on its release branch", func(t *testing.T) {
		mustGit(t, "update-ref", "refs/remotes/origin/release/v0.4", rc)
		if errs := verifyCommit(specFiles(t), mustParse(t, "0.4.0-rc.0"), rc, "origin"); len(errs) != 0 {
			t.Fatalf("verifyCommit reported %v", errs)
		}
	})
}

func TestParseTagRef(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantSHA string
		wantErr string
	}{
		{name: "annotated", json: `{"ref": "refs/tags/v0.4.0-beta.2", "object": {"type": "tag", "sha": "abc"}}`, wantSHA: "abc"},
		{name: "lightweight", json: `{"ref": "refs/tags/v0.4.0-beta.1", "object": {"type": "commit", "sha": "def"}}`, wantErr: "not an annotated tag"},
		{name: "invalid json", json: `[]`, wantErr: "unable to read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sha, err := parseTagRef([]byte(tt.json))
			if tt.wantErr == "" {
				if err != nil || sha != tt.wantSHA {
					t.Fatalf("parseTagRef = %q, %v", sha, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("parseTagRef = %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestParseTagVerification(t *testing.T) {
	tests := []struct {
		name       string
		json       string
		wantCommit string
		wantErr    string
	}{
		{name: "verified", json: `{"object": {"type": "commit", "sha": "c1"}, "verification": {"verified": true, "reason": "valid"}}`, wantCommit: "c1"},
		{name: "unsigned", json: `{"object": {"type": "commit", "sha": "c1"}, "verification": {"verified": false, "reason": "unsigned"}}`, wantErr: "unsigned"},
		{name: "unknown key", json: `{"object": {"type": "commit", "sha": "c1"}, "verification": {"verified": false, "reason": "unknown_key"}}`, wantErr: "unknown_key"},
		{name: "tag of a tag", json: `{"object": {"type": "tag", "sha": "t1"}, "verification": {"verified": true, "reason": "valid"}}`, wantErr: "does not point to a commit"},
		{name: "invalid json", json: `not json`, wantErr: "unable to read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commit, err := parseTagVerification([]byte(tt.json))
			if tt.wantErr == "" {
				if err != nil || commit != tt.wantCommit {
					t.Fatalf("parseTagVerification = %q, %v", commit, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("parseTagVerification = %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func containsError(errs []error, substr string) bool {
	for _, err := range errs {
		if strings.Contains(err.Error(), substr) {
			return true
		}
	}
	return false
}

func TestFindReleaseCommit(t *testing.T) {
	commit := newTestRepo(t)
	commit("0.4.0-beta.1", "[IGNORE] Prepare release v0.4.0-beta.1 (#1)")
	release := commit("0.4.0-beta.2", "[IGNORE] Prepare release v0.4.0-beta.2 (#2)")
	head := commit("0.4.0-beta.2", "[FEATURE] Merged after the release PR (#3)")
	mustGit(t, "update-ref", "refs/remotes/origin/main", head)

	got, err := findReleaseCommit(mustParse(t, "0.4.0-beta.2"), "origin")
	if err != nil || got != release {
		t.Fatalf("findReleaseCommit = %q, %v, want the release PR commit %q, not the branch head", got, err, release)
	}

	if _, err := findReleaseCommit(mustParse(t, "0.4.0-beta.3"), "origin"); err == nil || !strings.Contains(err.Error(), "no commit") {
		t.Fatalf("findReleaseCommit without release PR = %v, want a 'no commit' error", err)
	}

	duplicate := commit("0.4.0-beta.2", "[IGNORE] Prepare release v0.4.0-beta.2 (#4)")
	mustGit(t, "update-ref", "refs/remotes/origin/main", duplicate)
	if _, err := findReleaseCommit(mustParse(t, "0.4.0-beta.2"), "origin"); err == nil || !strings.Contains(err.Error(), "2 commits") {
		t.Fatalf("findReleaseCommit with two release PRs = %v, want an ambiguity error", err)
	}
}

func TestCheckSigningConfig(t *testing.T) {
	newTestRepo(t)
	mustGit(t, "config", "user.signingkey", "")
	if err := checkSigningConfig(); err == nil || !strings.Contains(err.Error(), "user.signingkey") {
		t.Fatalf("checkSigningConfig without key = %v, want an error naming user.signingkey", err)
	}
	mustGit(t, "config", "user.signingkey", "ABCDEF")
	mustGit(t, "config", "gpg.format", "openpgp")
	if err := checkSigningConfig(); err != nil {
		t.Fatalf("checkSigningConfig with a GPG key = %v", err)
	}
}

func TestCheckSigningConfigSSH(t *testing.T) {
	newTestRepo(t)
	dir := t.TempDir()
	const publicKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl maintainer@example.com"
	keyFile := filepath.Join(dir, "id_ed25519.pub")
	if err := os.WriteFile(keyFile, []byte(publicKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	signers := filepath.Join(dir, "allowed_signers")
	mustGit(t, "config", "gpg.format", "ssh")

	tests := []struct {
		name       string
		signingKey string
		signers    string // content of the allowed signers file, "" for no file configured
		wantErr    string
	}{
		{name: "no allowed signers file", signingKey: keyFile, wantErr: "gpg.ssh.allowedSignersFile"},
		{name: "key missing from the allowed signers file", signingKey: keyFile, signers: "maintainer@example.com ssh-ed25519 AAAAotherkey\n", wantErr: "not in"},
		{name: "key in the allowed signers file", signingKey: keyFile, signers: "maintainer@example.com " + publicKey + "\n"},
		{name: "literal key in the allowed signers file", signingKey: "key::" + publicKey, signers: "maintainer@example.com " + publicKey + "\n"},
		{name: "unreadable signing key", signingKey: filepath.Join(dir, "missing.pub"), signers: "x " + publicKey + "\n", wantErr: "unable to read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustGit(t, "config", "user.signingkey", tt.signingKey)
			if tt.signers == "" {
				_, _ = git("config", "--unset", "gpg.ssh.allowedSignersFile")
			} else {
				if err := os.WriteFile(signers, []byte(tt.signers), 0o600); err != nil {
					t.Fatal(err)
				}
				mustGit(t, "config", "gpg.ssh.allowedSignersFile", signers)
			}
			err := checkSigningConfig()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("checkSigningConfig = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("checkSigningConfig = %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestReleaseInstructions(t *testing.T) {
	got := releaseInstructions(mustParse(t, "0.4.0-beta.3"), "origin", "perses/spec")
	for _, want := range []string{
		"git push origin v0.4.0-beta.3",
		"https://github.com/perses/spec/actions/workflows/release.yml",
		"gh workflow run release.yml --repo perses/spec --field tag=v0.4.0-beta.3",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("releaseInstructions doesn't contain %q:\n%s", want, got)
		}
	}
}

func TestTagAlreadyExists(t *testing.T) {
	commit := newTestRepo(t)
	c := commit("0.4.0-beta.1", "release")
	mustGit(t, "tag", "v0.4.0-beta.1", c)
	if err := checkTagAbsent("v0.4.0-beta.1", ""); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("checkTagAbsent on an existing local tag = %v", err)
	}
	if err := checkTagAbsent("v0.4.0-beta.2", ""); err != nil {
		t.Fatalf("checkTagAbsent on a new tag = %v", err)
	}
}
