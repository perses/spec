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
	"github.com/perses/spec/cue/common"
	"github.com/perses/spec/cue/datasource"
)

#Panel: {
	kind: "Panel"
}

#Spec: {
	// Null entries are rejected on the Golang side.
	datasources?: [string]: datasource.#Spec
	panels: [string]:       #Panel
	// Grid layouts, or a single Tabs layout.
	layouts:  [...#GridLayout] | [#TabsLayout]
	duration: common.#DurationString | *"1h"
	// data binds a panel anchor. A dashboard link stays in the header menu.
	links?: [...(#Link) & {placement?: "header"}]
}
