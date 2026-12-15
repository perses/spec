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
)

// This file handles the files holding the version of a repository: reading, checking and bumping them. Which files a
// repository uses is given by its configuration (config.go).

// versionFiles are the files holding the version of a repository: the package.json and package-lock.json of its npm
// package directories, bumped with `npm version`.
type versionFiles struct {
	npmDirs []string
}

// newVersionFiles checks the configuration and returns its version files.
func newVersionFiles(c Config) (versionFiles, error) {
	if c.Repository == "" {
		return versionFiles{}, errors.New("invalid configuration: Repository is empty")
	}
	if len(c.NPMDirs) == 0 {
		return versionFiles{}, errors.New("invalid configuration: no version file, set NPMDirs")
	}
	return versionFiles{npmDirs: c.NPMDirs}, nil
}

func packageJSONPath(dir string) string { return path.Join(dir, "package.json") }
func packageLockPath(dir string) string { return path.Join(dir, "package-lock.json") }

// paths returns every version file, relative to the root of the repository.
func (f versionFiles) paths() []string {
	var paths []string
	for _, dir := range f.npmDirs {
		paths = append(paths, packageJSONPath(dir), packageLockPath(dir))
	}
	return paths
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
