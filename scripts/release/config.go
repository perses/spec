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

// config is the release configuration of perses/spec. It is the only file of the release tool that differs between
// repositories.
var config = Config{
	Repository: "perses/spec",
	// ts/package.json and ts/package-lock.json, bumped with `npm version`.
	NPMDirs: []string{"ts"},
	VersionFiles: []VersionFile{
		// The version of the project, not the ones of its plugins and dependencies.
		{Path: "java/pom.xml", Pattern: `<artifactId>spec</artifactId>\s*<version>([^<]+)</version>`},
	},
	// Release candidates and final releases need a release branch, which isn't supported yet.
	BetasOnly: true,
}
