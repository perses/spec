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

const testPom = `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
    <modelVersion>4.0.0</modelVersion>

    <groupId>dev.perses</groupId>
    <artifactId>spec</artifactId>
    <version>0.4.0-beta.1</version>
    <packaging>jar</packaging>

    <build>
        <plugins>
            <plugin>
                <groupId>org.apache.maven.plugins</groupId>
                <artifactId>maven-compiler-plugin</artifactId>
                <version>3.16.0</version>
            </plugin>
        </plugins>
    </build>
    <dependencies>
        <dependency>
            <groupId>com.fasterxml.jackson.core</groupId>
            <artifactId>jackson-databind</artifactId>
            <version>2.23.0</version>
        </dependency>
    </dependencies>
</project>
`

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
	valid := VersionFile{Path: "VERSION", Pattern: `^(\S+)\s*$`}
	tests := []struct {
		name    string
		config  Config
		wantErr string
	}{
		{name: "configuration of this repository", config: config},
		{name: "plain VERSION file", config: Config{Repository: "perses/perses", VersionFiles: []VersionFile{valid}}},
		{name: "no repository", config: Config{NPMDirs: []string{"ts"}}, wantErr: "Repository"},
		{name: "no version file", config: Config{Repository: "perses/spec"}, wantErr: "no version file"},
		{name: "empty path", config: Config{Repository: "perses/spec", VersionFiles: []VersionFile{{Pattern: `(.+)`}}}, wantErr: "Path and Pattern"},
		{name: "no capture group", config: Config{Repository: "perses/spec", VersionFiles: []VersionFile{{Path: "VERSION", Pattern: `.+`}}}, wantErr: "exactly one capture group"},
		{name: "two capture groups", config: Config{Repository: "perses/spec", VersionFiles: []VersionFile{{Path: "VERSION", Pattern: `(a)(b)`}}}, wantErr: "exactly one capture group"},
		{name: "invalid regexp", config: Config{Repository: "perses/spec", VersionFiles: []VersionFile{{Path: "VERSION", Pattern: `(`}}}, wantErr: "invalid regexp"},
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
	got := strings.Join(specFiles(t).paths(), " ")
	if got != "ts/package.json ts/package-lock.json java/pom.xml" {
		t.Fatalf("paths() = %q", got)
	}
}

func TestPatternVersion(t *testing.T) {
	pom := specFiles(t).patterns[0]
	got, err := pom.version(testPom)
	if err != nil || got != "0.4.0-beta.1" {
		t.Fatalf("version = %q, %v", got, err)
	}
	if _, err := pom.version("<project><artifactId>other</artifactId><version>1.0.0</version></project>"); err == nil {
		t.Fatalf("version should fail when the pattern doesn't match")
	}

	updated, err := pom.setVersion(testPom, "0.4.0-beta.2")
	if err != nil {
		t.Fatalf("setVersion returned an error: %v", err)
	}
	want := strings.Replace(testPom, "<version>0.4.0-beta.1</version>", "<version>0.4.0-beta.2</version>", 1)
	if updated != want {
		t.Fatalf("setVersion changed more than the project version:\n%s", updated)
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
		"java/pom.xml":         strings.Replace(testPom, "0.4.0-beta.1", "0.4.0-beta.2", 1),
	}
	v := mustParse(t, "0.4.0-beta.2")
	if errs := files.check(content, v); len(errs) != 0 {
		t.Fatalf("check reported %v", errs)
	}

	content["java/pom.xml"] = testPom
	errs := files.check(content, v)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "java/pom.xml") {
		t.Fatalf("check should report the pom only, got %v", errs)
	}

	delete(content, "ts/package-lock.json")
	if errs := files.check(content, v); len(errs) != 2 {
		t.Fatalf("check should report the missing lock file and the pom, got %v", errs)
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
	for _, d := range []string{"ts", "java"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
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
		write("java/pom.xml", strings.Replace(testPom, "0.4.0-beta.1", version, 1))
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
