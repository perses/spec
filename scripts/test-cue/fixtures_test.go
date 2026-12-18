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

package testcue

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	// The cue commands are run from schemasDir, so that cue.mod/module.cue is found to resolve the imports.
	schemasDir        = "../../cue"
	fixturesDir       = "../../cue-test"
	invalidDir        = "invalid"
	expectErrorPrefix = "// expect-error:"
)

// dirsInScope lists the subdirectories of schemasDir to validate.
var dirsInScope = []string{"dashboard", "datasource"}

// cueCommand returns the path of the CUE CLI. The test is skipped when it is not installed.
func cueCommand(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("cue")
	if err != nil {
		t.Skip("CUE CLI is required for schema validation tests")
	}
	return path
}

// findPackages returns dir and its subdirectories, relative to schemasDir.
// NB: this assumes one package per directory. CUE allows several, but this is not used here.
func findPackages(t *testing.T, dir string) []string {
	t.Helper()
	var packages []string
	err := filepath.WalkDir(filepath.Join(schemasDir, dir), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		pkg, err := filepath.Rel(schemasDir, path)
		packages = append(packages, pkg)
		return err
	})
	if err != nil {
		t.Fatalf("failed to find the packages of %s: %v", dir, err)
	}
	return packages
}

// cueFiles returns the .cue files of dir, relative to schemasDir.
func cueFiles(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.cue"))
	if err != nil {
		t.Fatalf("failed to list the CUE files of %s: %v", dir, err)
	}
	for i, file := range files {
		if files[i], err = filepath.Rel(schemasDir, file); err != nil {
			t.Fatalf("failed to get the relative path of %s: %v", file, err)
		}
	}
	return files
}

// vet runs `cue vet` from schemasDir and returns its output.
func vet(cue string, args ...string) (string, error) {
	cmd := exec.Command(cue, append([]string{"vet"}, args...)...)
	cmd.Dir = schemasDir
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// expectedError returns the message declared by the "// expect-error:" comment of the given fixture.
func expectedError(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("failed to read %s: %v", file, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if expected, ok := strings.CutPrefix(line, expectErrorPrefix); ok && len(strings.TrimSpace(expected)) > 0 {
			return strings.TrimSpace(expected)
		}
	}
	t.Fatalf("%s: missing %q comment declaring the expected error", file, expectErrorPrefix)
	return ""
}

// TestFixtures vets each schema package together with the fixtures of its test package, so that CUE merges the files
// of the same package and resolves the imports.
//
// Each file of the optional invalid/ subdirectory of a test package is a negative test: it is vetted alone with the
// schema package and must be rejected with an error containing the message declared by its "// expect-error:" comment.
func TestFixtures(t *testing.T) {
	cue := cueCommand(t)
	tested := 0
	for _, dir := range dirsInScope {
		for _, pkg := range findPackages(t, dir) {
			fixtures := filepath.Join(fixturesDir, pkg)
			if _, err := os.Stat(fixtures); os.IsNotExist(err) {
				continue
			}
			tested++
			t.Run(pkg, func(t *testing.T) {
				schemas := cueFiles(t, filepath.Join(schemasDir, pkg))
				if output, err := vet(cue, slices.Concat(schemas, cueFiles(t, fixtures))...); err != nil {
					t.Errorf("the fixtures of %s are rejected:\n%s", fixtures, output)
				}
				for _, file := range cueFiles(t, filepath.Join(fixtures, invalidDir)) {
					t.Run(filepath.Base(file), func(t *testing.T) {
						expected := expectedError(t, filepath.Join(schemasDir, file))
						// Values must be concrete (-c), so that missing required fields are reported too.
						output, err := vet(cue, slices.Concat([]string{"-c"}, schemas, []string{file})...)
						switch {
						case err == nil:
							t.Errorf("expected an error containing %q, but the file is valid", expected)
						case !strings.Contains(output, expected):
							t.Errorf("expected an error containing %q, got:\n%s", expected, output)
						}
					})
				}
			})
		}
	}
	if tested == 0 {
		t.Fatalf("no fixture found in %s", fixturesDir)
	}
}
