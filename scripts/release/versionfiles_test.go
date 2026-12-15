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

// specFiles returns the version files of the configuration of perses/spec (config.go), which the tests use.
func specFiles(t *testing.T) versionFiles {
	t.Helper()
	files, err := newVersionFiles(config)
	if err != nil {
		t.Fatalf("the configuration of the repository is invalid: %v", err)
	}
	return files
}

func TestNewVersionFiles(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr string
	}{
		{name: "configuration of this repository", config: config},
		{name: "several npm directories", config: Config{Repository: "perses/shared", NPMDirs: []string{"components", "dashboards"}}},
		{name: "no repository", config: Config{NPMDirs: []string{"ts"}}, wantErr: "Repository"},
		{name: "no version file", config: Config{Repository: "perses/spec"}, wantErr: "no version file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newVersionFiles(tt.config)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("newVersionFiles = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("newVersionFiles = %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestVersionFilesPaths(t *testing.T) {
	if got := strings.Join(specFiles(t).paths(), " "); got != "ts/package.json ts/package-lock.json" {
		t.Fatalf("paths() = %q", got)
	}
}

func TestPackageVersions(t *testing.T) {
	pkg := `{"name": "@perses-dev/spec", "version": "0.4.0-beta.1"}`
	lock := `{"name": "@perses-dev/spec", "version": "0.4.0-beta.1", "packages": {"": {"version": "0.4.0-beta.2"}}}`
	got, err := packageJSONVersion("ts/package.json", []byte(pkg))
	if err != nil || got != "0.4.0-beta.1" {
		t.Fatalf("packageJSONVersion = %q, %v", got, err)
	}
	gotLock, gotRoot, err := packageLockVersions("ts/package-lock.json", []byte(lock))
	if err != nil || gotLock != "0.4.0-beta.1" || gotRoot != "0.4.0-beta.2" {
		t.Fatalf("packageLockVersions = %q, %q, %v", gotLock, gotRoot, err)
	}
}

func TestCheckVersionFiles(t *testing.T) {
	files := specFiles(t)
	content := map[string]string{
		"ts/package.json":      `{"version": "0.4.0-beta.2"}`,
		"ts/package-lock.json": `{"version": "0.4.0-beta.2", "packages": {"": {"version": "0.4.0-beta.2"}}}`,
	}
	v := mustParse(t, "0.4.0-beta.2")
	if errs := files.check(content, v); len(errs) != 0 {
		t.Fatalf("check reported %v", errs)
	}

	content["ts/package-lock.json"] = `{"version": "0.4.0-beta.2", "packages": {"": {"version": "0.4.0-beta.1"}}}`
	errs := files.check(content, v)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), `ts/package-lock.json (packages[""])`) {
		t.Fatalf("check should report the root package of the lock file only, got %v", errs)
	}

	delete(content, "ts/package-lock.json")
	content["ts/package.json"] = `{"version": "0.4.0-beta.1"}`
	if errs := files.check(content, v); len(errs) != 2 {
		t.Fatalf("check should report the package.json version and the missing lock file, got %v", errs)
	}
}

func TestNPMPackageName(t *testing.T) {
	newTestRepo(t)("0.4.0-beta.1", "init")
	name, err := specFiles(t).npmPackageName()
	if err != nil || name != "@perses-dev/spec" {
		t.Fatalf("npmPackageName = %q, %v", name, err)
	}
	if _, err := (versionFiles{}).npmPackageName(); err == nil {
		t.Fatalf("npmPackageName without npm directory should fail")
	}
}

// newTestRepo creates a git repository in a temporary directory, makes it the current directory, and returns a
// function committing the version files of specFiles at the given version with the given subject.
func newTestRepo(t *testing.T) func(version string, subject string) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	mustGit(t, "init", "--quiet", "--initial-branch=main")
	mustGit(t, "config", "user.email", "test@example.com")
	mustGit(t, "config", "user.name", "test")
	mustGit(t, "config", "commit.gpgSign", "false")
	mustGit(t, "config", "tag.gpgSign", "false")
	if err := os.MkdirAll(filepath.Join(dir, "ts"), 0o755); err != nil {
		t.Fatal(err)
	}
	return func(version string, subject string) string {
		t.Helper()
		write := func(path string, content string) {
			if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write("ts/package.json", `{"name": "@perses-dev/spec", "version": "`+version+`"}`)
		write("ts/package-lock.json", `{"version": "`+version+`", "packages": {"": {"version": "`+version+`"}}}`)
		mustGit(t, "add", ".")
		mustGit(t, "commit", "--quiet", "--allow-empty", "-m", subject)
		return mustGit(t, "rev-parse", "HEAD")
	}
}

func mustGit(t *testing.T, args ...string) string {
	t.Helper()
	out, err := git(args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
