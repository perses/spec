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
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
)

// This file defines what a release version is: its format (X.Y.Z, X.Y.Z-beta.N, X.Y.Z-rc.N), its order, the branch it
// is released from, and the npm dist-tag it is published with.

// preKind is the kind of prerelease. The zero value is a final release.
type preKind int

const (
	preNone preKind = iota
	preBeta
	preRC
)

// rank orders the kinds: a beta comes before a release candidate, which comes before the final release.
func (k preKind) rank() int {
	switch k {
	case preBeta:
		return 0
	case preRC:
		return 1
	default:
		return 2
	}
}

// mainBranch is the branch betas are released from.
const mainBranch = "main"

var versionRegexp = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-(beta|rc)\.(0|[1-9]\d*))?$`)

// Version is a release version: X.Y.Z, X.Y.Z-beta.N or X.Y.Z-rc.N.
type Version struct {
	Major  int
	Minor  int
	Patch  int
	Pre    preKind
	PreNum int
}

// ParseVersion parses a release version without the "v" prefix.
func ParseVersion(s string) (Version, error) {
	m := versionRegexp.FindStringSubmatch(s)
	if m == nil {
		return Version{}, fmt.Errorf("invalid version %q: expected X.Y.Z, X.Y.Z-beta.N or X.Y.Z-rc.N", s)
	}
	v := Version{}
	v.Major, _ = strconv.Atoi(m[1])
	v.Minor, _ = strconv.Atoi(m[2])
	v.Patch, _ = strconv.Atoi(m[3])
	switch m[4] {
	case "beta":
		v.Pre = preBeta
	case "rc":
		v.Pre = preRC
	}
	if v.Pre != preNone {
		v.PreNum, _ = strconv.Atoi(m[5])
	}
	return v, nil
}

// ParseTag parses a release tag: "v" followed by a release version.
func ParseTag(tag string) (Version, error) {
	if len(tag) < 2 || tag[0] != 'v' {
		return Version{}, fmt.Errorf("invalid tag %q: expected vX.Y.Z, vX.Y.Z-beta.N or vX.Y.Z-rc.N", tag)
	}
	v, err := ParseVersion(tag[1:])
	if err != nil {
		return Version{}, fmt.Errorf("invalid tag %q: expected vX.Y.Z, vX.Y.Z-beta.N or vX.Y.Z-rc.N", tag)
	}
	return v, nil
}

func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	switch v.Pre {
	case preBeta:
		s += fmt.Sprintf("-beta.%d", v.PreNum)
	case preRC:
		s += fmt.Sprintf("-rc.%d", v.PreNum)
	}
	return s
}

// Tag returns the release tag of the version.
func (v Version) Tag() string {
	return "v" + v.String()
}

// IsPrerelease reports whether the version is a beta or a release candidate.
func (v Version) IsPrerelease() bool {
	return v.Pre != preNone
}

// IsBeta reports whether the version is a beta.
func (v Version) IsBeta() bool {
	return v.Pre == preBeta
}

// Series returns "X.Y".
func (v Version) Series() string {
	return fmt.Sprintf("%d.%d", v.Major, v.Minor)
}

// ReleaseBranch returns the branch the version must be released from: main for a beta, release/vX.Y otherwise.
func (v Version) ReleaseBranch() string {
	if v.IsBeta() {
		return mainBranch
	}
	return "release/v" + v.Series()
}

// Compare returns -1, 0 or 1 if v is older than, equal to or newer than o.
func (v Version) Compare(o Version) int {
	return cmp.Or(
		cmp.Compare(v.Major, o.Major),
		cmp.Compare(v.Minor, o.Minor),
		cmp.Compare(v.Patch, o.Patch),
		cmp.Compare(v.Pre.rank(), o.Pre.rank()),
		cmp.Compare(v.PreNum, o.PreNum),
	)
}

// releaseVersions returns the versions of the release tags among tags, ignoring the other tags.
func releaseVersions(tags []string) []Version {
	var versions []Version
	for _, tag := range tags {
		if v, err := ParseTag(tag); err == nil {
			versions = append(versions, v)
		}
	}
	return versions
}

// PreviousTag returns the newest release tag older than v, or "" when there is none.
func PreviousTag(v Version, tags []string) string {
	var previous *Version
	for _, t := range releaseVersions(tags) {
		if t.Compare(v) < 0 && (previous == nil || t.Compare(*previous) > 0) {
			previous = &t
		}
	}
	if previous == nil {
		return ""
	}
	return previous.Tag()
}

// PreviousFinalTag returns the newest final release tag older than v, or "" when there is none.
func PreviousFinalTag(v Version, tags []string) string {
	var finals []string
	for _, t := range releaseVersions(tags) {
		if !t.IsPrerelease() {
			finals = append(finals, t.Tag())
		}
	}
	return PreviousTag(v, finals)
}

// LatestTag returns the newest release version among tags.
func LatestTag(tags []string) (Version, bool) {
	versions := releaseVersions(tags)
	if len(versions) == 0 {
		return Version{}, false
	}
	latest := versions[0]
	for _, t := range versions[1:] {
		if t.Compare(latest) > 0 {
			latest = t
		}
	}
	return latest, true
}

// distTag returns the npm dist-tag of a release, given the version currently tagged `latest` ("" if none), so that
// `latest` never moves backwards: prereleases get `next`, a final release gets `latest` only when it is newer than the
// current `latest`, and `latest-X.Y` otherwise, as npm does for its own older lines. npm rejects dist-tags that parse as a
// semver range, such as `vX.Y`.
func distTag(v Version, latest string) (string, error) {
	if v.IsPrerelease() {
		return "next", nil
	}
	if latest == "" {
		return "latest", nil
	}
	current, err := ParseVersion(latest)
	if err != nil {
		return "", fmt.Errorf("unable to compare with the current latest: %w", err)
	}
	if v.Compare(current) > 0 {
		return "latest", nil
	}
	return "latest-" + v.Series(), nil
}

// parseLatestDistTag reads the output of `npm view <package> dist-tags --json`.
func parseLatestDistTag(data []byte) (string, error) {
	var tags map[string]string
	if err := json.Unmarshal(data, &tags); err != nil {
		return "", fmt.Errorf("unable to read the npm dist-tags: %w", err)
	}
	return tags["latest"], nil
}

// npmDistTag prints the dist-tag of the release, reading the current `latest` from the npm registry.
func npmDistTag(files versionFiles, v Version) error {
	name, err := files.npmPackageName()
	if err != nil {
		return err
	}
	out, err := run("", "npm", "view", name, "dist-tags", "--json")
	if err != nil {
		return err
	}
	latest, err := parseLatestDistTag([]byte(out))
	if err != nil {
		return err
	}
	tag, err := distTag(v, latest)
	if err != nil {
		return err
	}
	fmt.Println(tag)
	return nil
}
