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
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
)

// This file handles the files holding the version of a repository: reading, checking and bumping them. Which files a
// repository uses is given by its configuration (config.go).

// versionFiles are the files holding the version of a repository.
type versionFiles struct {
	// npmDirs are npm package directories: their package.json and package-lock.json are bumped with `npm version`.
	npmDirs []string
	// patterns are the other files holding the version.
	patterns []versionPattern
}

// versionPattern is a file whose version is the single capture group of a regexp.
type versionPattern struct {
	path string
	re   *regexp.Regexp
}

// newVersionFiles checks the configuration and returns its version files.
func newVersionFiles(c Config) (versionFiles, error) {
	if c.Repository == "" {
		return versionFiles{}, errors.New("invalid configuration: Repository is empty")
	}
	if len(c.NPMDirs) == 0 && len(c.VersionFiles) == 0 {
		return versionFiles{}, errors.New("invalid configuration: no version file, set NPMDirs or VersionFiles")
	}
	files := versionFiles{npmDirs: c.NPMDirs}
	for _, vf := range c.VersionFiles {
		if vf.Path == "" || vf.Pattern == "" {
			return versionFiles{}, fmt.Errorf("invalid version file %+v: Path and Pattern are required", vf)
		}
		re, err := regexp.Compile(vf.Pattern)
		if err != nil {
			return versionFiles{}, fmt.Errorf("invalid version file %s: invalid regexp: %w", vf.Path, err)
		}
		if re.NumSubexp() != 1 {
			return versionFiles{}, fmt.Errorf("invalid version file %s: the pattern must have exactly one capture group, the version", vf.Path)
		}
		files.patterns = append(files.patterns, versionPattern{path: vf.Path, re: re})
	}
	return files, nil
}

func packageJSONPath(dir string) string { return path.Join(dir, "package.json") }
func packageLockPath(dir string) string { return path.Join(dir, "package-lock.json") }

// paths returns every version file, relative to the root of the repository.
func (f versionFiles) paths() []string {
	var paths []string
	for _, dir := range f.npmDirs {
		paths = append(paths, packageJSONPath(dir), packageLockPath(dir))
	}
	for _, p := range f.patterns {
		paths = append(paths, p.path)
	}
	return paths
}

func (p versionPattern) version(content string) (string, error) {
	m := p.re.FindStringSubmatch(content)
	if m == nil {
		return "", fmt.Errorf("%s: no match for %q", p.path, p.re)
	}
	return m[1], nil
}

func (p versionPattern) setVersion(content string, version string) (string, error) {
	loc := p.re.FindStringSubmatchIndex(content)
	if loc == nil {
		return "", fmt.Errorf("%s: no match for %q", p.path, p.re)
	}
	// loc[2]:loc[3] is the capture group, the version.
	return content[:loc[2]] + version + content[loc[3]:], nil
}

func packageJSONVersion(filePath string, data []byte) (string, error) {
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return "", fmt.Errorf("%s: %w", filePath, err)
	}
	return pkg.Version, nil
}

// packageLockVersions returns the version at the top of the lock file and the version of its root package.
func packageLockVersions(filePath string, data []byte) (string, string, error) {
	var lock struct {
		Version  string `json:"version"`
		Packages map[string]struct {
			Version string `json:"version"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return "", "", fmt.Errorf("%s: %w", filePath, err)
	}
	return lock.Version, lock.Packages[""].Version, nil
}

// check returns an error for each version file missing from content (path -> content) or not matching v.
func (f versionFiles) check(content map[string]string, v Version) []error {
	want := v.String()
	var errs []error
	mismatch := func(filePath string, got string) {
		if got != want {
			errs = append(errs, fmt.Errorf("%s: version is %q, expected %q", filePath, got, want))
		}
	}
	read := func(filePath string) (string, bool) {
		c, ok := content[filePath]
		if !ok {
			errs = append(errs, fmt.Errorf("%s: file not found", filePath))
		}
		return c, ok
	}
	for _, dir := range f.npmDirs {
		if c, ok := read(packageJSONPath(dir)); ok {
			if got, err := packageJSONVersion(packageJSONPath(dir), []byte(c)); err != nil {
				errs = append(errs, err)
			} else {
				mismatch(packageJSONPath(dir), got)
			}
		}
		if c, ok := read(packageLockPath(dir)); ok {
			if got, gotRoot, err := packageLockVersions(packageLockPath(dir), []byte(c)); err != nil {
				errs = append(errs, err)
			} else {
				mismatch(packageLockPath(dir), got)
				mismatch(packageLockPath(dir)+` (packages[""])`, gotRoot)
			}
		}
	}
	for _, p := range f.patterns {
		if c, ok := read(p.path); ok {
			if got, err := p.version(c); err != nil {
				errs = append(errs, err)
			} else {
				mismatch(p.path, got)
			}
		}
	}
	return errs
}

// at returns the content of the version files at the given commit. Missing files are left out.
func (f versionFiles) at(commit string) map[string]string {
	content := map[string]string{}
	for _, filePath := range f.paths() {
		if c, err := git("show", commit+":"+filePath); err == nil {
			content[filePath] = c
		}
	}
	return content
}

// bump sets the version in every version file of the working tree.
func (f versionFiles) bump(v Version) error {
	for _, dir := range f.npmDirs {
		// npm updates package.json and package-lock.json together.
		if _, err := run(dir, "npm", "version", v.String(), "--no-git-tag-version", "--allow-same-version", "--ignore-scripts"); err != nil {
			return err
		}
	}
	for _, p := range f.patterns {
		content, err := os.ReadFile(p.path)
		if err != nil {
			return err
		}
		updated, err := p.setVersion(string(content), v.String())
		if err != nil {
			return err
		}
		if err := os.WriteFile(p.path, []byte(updated), 0o644); err != nil { // nolint: gosec
			return err
		}
	}
	return nil
}

// npmPackageName returns the name of the package of the first npm directory, used to read the current dist-tags.
func (f versionFiles) npmPackageName() (string, error) {
	if len(f.npmDirs) == 0 {
		return "", errors.New("no npm package: NPMDirs is empty in the configuration")
	}
	filePath := packageJSONPath(f.npmDirs[0])
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	var pkg struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return "", fmt.Errorf("%s: %w", filePath, err)
	}
	return pkg.Name, nil
}
