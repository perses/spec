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

import (
	"list"

	"github.com/perses/spec/cue/common"
)

#LayoutKind: #enumLayoutKind

#VisibilityOperator: #enumVisibilityOperator

#GridItem: {
	// A grid item has a strictly positive size and a non-negative position.
	// The number of columns of the grid is left to the implementation.
	x:      >=0
	y:      >=0
	width:  >=1
	height: >=1
	// `cue get go` generates an optional and nullable field from the *JSONRef pointer,
	// but a grid item must always reference a panel.
	content!: common.#JSONRef
}

#LayoutSpec: #GridLayoutSpec | #TabLayoutSpec

#GridLayout: {
	kind: "Grid"          @go(Kind)
	spec: #GridLayoutSpec @go(Spec)
}

#TabsLayout: {
	kind: "Tabs"         @go(Kind)
	spec: #TabLayoutSpec @go(Spec)
}

#Layout: #GridLayout | #TabsLayout

#TabItem: {
	// Unique within the Tabs layout.
	name:     common.#ID             @go(Name)
	display?: null | common.#Display @go(Display,*common.Display)
	// Required, but can be empty.
	layouts!: [...#GridLayout] @go(Layouts,[]GridLayout)
}

#TabLayoutSpec: {
	tabs!: [#TabItem, ...#TabItem]
	// When not set, the first tab is shown.
	defaultTab?:     null | common.#ID
	_uniqueTabNames: {for i, tab in tabs {(tab.name): i}}
	if (defaultTab & string) != _|_ {
		_defaultTabExists: true & list.Contains([for tab in tabs {tab.name}], defaultTab)
	}
}
