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

package dashboard

gridLayout: #Layout & {
	kind: "Grid"
	spec: items: [{x: 0, y: 0, width: 12, height: 6, content: {"$ref": "#/panels/cpu"}}]
}
tabsLayout: #Layout & {
	kind: "Tabs"
	spec: {
		defaultTab: "details"
		tabs: [{
			name: "overview"
			display: name: "Overview"
			layouts: [{
				kind: "Grid"
				spec: {
					display: title: "CPU"
					items: [{x: 0, y: 0, width: 12, height: 6, content: {"$ref": "#/panels/cpu"}}]
				}
			}]
		}, {
			name:    "details"
			layouts: []
		}]
	}
}
tabsDashboard: #Spec & {
	panels:   {}
	layouts:  [tabsLayout]
	duration: "1h"
}
tabsLayoutWithoutDefaultTab: #Layout & {
	kind: "Tabs"
	spec: tabs: [{name: "overview", layouts: []}]
}
tabsLayoutWithNullDefaultTab: #Layout & {
	kind: "Tabs"
	spec: {
		defaultTab: null
		tabs: [{name: "overview", layouts: []}]
	}
}
gridDashboard: #Spec & {
	panels:   {}
	layouts:  [gridLayout, gridLayout]
	duration: "1h"
}
wideGridLayout: #Layout & {
	kind: "Grid"
	spec: items: [
		{x: 0, y: 0, width: 24, height: 6, content: {"$ref": "#/panels/cpu"}},
		{x: 20, y: 6, width: 40, height: 6, content: {"$ref": "#/panels/memory"}},
	]
}
