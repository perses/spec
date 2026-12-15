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

func TestParseVersion(t *testing.T) {
	tests := []struct {
		input   string
		want    Version
		wantErr bool
	}{
		{input: "0.4.0", want: Version{Major: 0, Minor: 4, Patch: 0}},
		{input: "1.12.3", want: Version{Major: 1, Minor: 12, Patch: 3}},
		{input: "0.4.0-beta.0", want: Version{Major: 0, Minor: 4, Patch: 0, Pre: preBeta, PreNum: 0}},
		{input: "0.4.0-beta.12", want: Version{Major: 0, Minor: 4, Patch: 0, Pre: preBeta, PreNum: 12}},
		{input: "0.4.0-rc.1", want: Version{Major: 0, Minor: 4, Patch: 0, Pre: preRC, PreNum: 1}},
		{input: "v0.4.0", wantErr: true},
		{input: "0.4", wantErr: true},
		{input: "0.4.0-alpha.1", wantErr: true},
		{input: "0.4.0-beta", wantErr: true},
		{input: "0.4.0-beta.01", wantErr: true},
		{input: "00.4.0", wantErr: true},
		{input: "0.4.0+build", wantErr: true},
		{input: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseVersion(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseVersion(%q) = %v, want an error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseVersion(%q) returned an error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("ParseVersion(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
			if got.String() != tt.input {
				t.Fatalf("String() = %q, want %q", got.String(), tt.input)
			}
			if got.Tag() != "v"+tt.input {
				t.Fatalf("Tag() = %q, want %q", got.Tag(), "v"+tt.input)
			}
		})
	}
}

func TestParseTag(t *testing.T) {
	v, err := ParseTag("v0.4.0-beta.2")
	if err != nil || v.String() != "0.4.0-beta.2" {
		t.Fatalf("ParseTag(v0.4.0-beta.2) = %v, %v", v, err)
	}
	for _, tag := range []string{"0.4.0", "tempo/v0.4.0", "vv0.4.0", "v0.4.0-alpha.0"} {
		if _, err := ParseTag(tag); err == nil {
			t.Fatalf("ParseTag(%q) should fail", tag)
		}
	}
}

func TestCompare(t *testing.T) {
	// Sorted from the oldest to the newest.
	ordered := []string{
		"0.3.0-beta.1",
		"0.3.0-beta.2",
		"0.3.0-beta.10",
		"0.3.0-rc.0",
		"0.3.0-rc.1",
		"0.3.0",
		"0.3.1",
		"0.4.0-beta.0",
		"0.4.0",
		"0.10.0",
		"1.0.0",
	}
	for i := range ordered {
		for j := range ordered {
			a := mustParse(t, ordered[i])
			b := mustParse(t, ordered[j])
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := a.Compare(b); got != want {
				t.Fatalf("Compare(%s, %s) = %d, want %d", a, b, got, want)
			}
		}
	}
}

func TestVersionProperties(t *testing.T) {
	tests := []struct {
		input        string
		isPrerelease bool
		isBeta       bool
		series       string
		branch       string
	}{
		{input: "0.4.0-beta.2", isPrerelease: true, isBeta: true, series: "0.4", branch: "main"},
		{input: "0.4.0-rc.0", isPrerelease: true, series: "0.4", branch: "release/v0.4"},
		{input: "0.4.0", series: "0.4", branch: "release/v0.4"},
		{input: "1.2.3", series: "1.2", branch: "release/v1.2"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			v := mustParse(t, tt.input)
			if v.IsPrerelease() != tt.isPrerelease {
				t.Errorf("IsPrerelease() = %t, want %t", v.IsPrerelease(), tt.isPrerelease)
			}
			if v.IsBeta() != tt.isBeta {
				t.Errorf("IsBeta() = %t, want %t", v.IsBeta(), tt.isBeta)
			}
			if v.Series() != tt.series {
				t.Errorf("Series() = %q, want %q", v.Series(), tt.series)
			}
			if v.ReleaseBranch() != tt.branch {
				t.Errorf("ReleaseBranch() = %q, want %q", v.ReleaseBranch(), tt.branch)
			}
		})
	}
}

func TestPreviousTag(t *testing.T) {
	tags := []string{
		"v0.3.0-beta.1", "v0.3.0-rc.0", "v0.3.0", "v0.4.0-beta.0", "v0.4.0-beta.1",
		"not-a-version", "v0.4.0-alpha.0", "tempo/v0.9.0",
	}
	tests := []struct {
		version string
		want    string
	}{
		{version: "0.4.0-beta.2", want: "v0.4.0-beta.1"},
		{version: "0.4.0-beta.1", want: "v0.4.0-beta.0"},
		{version: "0.4.0-beta.0", want: "v0.3.0"},
		{version: "0.3.0", want: "v0.3.0-rc.0"},
		{version: "0.3.0-beta.1", want: ""},
		{version: "0.4.0", want: "v0.4.0-beta.1"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			if got := PreviousTag(mustParse(t, tt.version), tags); got != tt.want {
				t.Fatalf("PreviousTag(%s) = %q, want %q", tt.version, got, tt.want)
			}
		})
	}
}

func TestPreviousFinalTag(t *testing.T) {
	tags := []string{
		"v0.3.0-beta.1", "v0.3.0-rc.0", "v0.3.0", "v0.3.1", "v0.4.0-beta.0", "v0.4.0-beta.1", "v0.4.0-rc.0",
		"not-a-version", "tempo/v0.9.0",
	}
	tests := []struct {
		version string
		want    string
	}{
		{version: "0.4.0", want: "v0.3.1"},
		{version: "0.3.1", want: "v0.3.0"},
		{version: "0.3.0", want: ""},
		{version: "0.5.0", want: "v0.3.1"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			if got := PreviousFinalTag(mustParse(t, tt.version), tags); got != tt.want {
				t.Fatalf("PreviousFinalTag(%s) = %q, want %q", tt.version, got, tt.want)
			}
		})
	}
}

func TestLatestTag(t *testing.T) {
	got, ok := LatestTag([]string{"v0.3.0", "v0.4.0-beta.1", "v0.4.0-beta.0", "garbage", "tempo/v1.0.0"})
	if !ok || got.Tag() != "v0.4.0-beta.1" {
		t.Fatalf("LatestTag = %v, %t", got, ok)
	}
	if _, ok := LatestTag([]string{"garbage"}); ok {
		t.Fatalf("LatestTag without release tags should return false")
	}
}

func mustParse(t *testing.T, s string) Version {
	t.Helper()
	v, err := ParseVersion(s)
	if err != nil {
		t.Fatalf("ParseVersion(%q): %v", s, err)
	}
	return v
}

func TestDistTag(t *testing.T) {
	tests := []struct {
		name    string
		version string
		latest  string
		want    string
		wantErr bool
	}{
		{name: "beta release", version: "0.4.0-beta.2", latest: "0.3.0", want: "next"},
		{name: "release candidate", version: "0.4.0-rc.0", latest: "0.3.0", want: "next"},
		{name: "new final release", version: "0.4.0", latest: "0.3.0", want: "latest"},
		{name: "patch of the latest series", version: "0.4.1", latest: "0.4.0", want: "latest"},
		{name: "patch of an older series", version: "0.3.1", latest: "0.4.0", want: "latest-0.3"},
		{name: "same version as latest", version: "0.4.0", latest: "0.4.0", want: "latest-0.4"},
		{name: "first publication", version: "0.1.0", latest: "", want: "latest"},
		{name: "invalid latest", version: "0.4.0", latest: "garbage", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := distTag(mustParse(t, tt.version), tt.latest)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("distTag = %q, want an error", got)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("distTag(%s, %q) = %q, %v, want %q", tt.version, tt.latest, got, err, tt.want)
			}
		})
	}
}

func TestParseDistTags(t *testing.T) {
	got, err := parseLatestDistTag([]byte(`{"latest": "0.3.0", "next": "0.4.0-beta.1"}`))
	if err != nil || got != "0.3.0" {
		t.Fatalf("parseLatestDistTag = %q, %v", got, err)
	}
	if got, err := parseLatestDistTag([]byte(`{"next": "0.4.0-beta.1"}`)); err != nil || got != "" {
		t.Fatalf("parseLatestDistTag without latest = %q, %v", got, err)
	}
	if _, err := parseLatestDistTag([]byte(`oops`)); err == nil {
		t.Fatalf("parseLatestDistTag should fail on invalid JSON")
	}
}
