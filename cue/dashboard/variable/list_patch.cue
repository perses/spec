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

package variable

import "list"

// A default value is marshalled as a string, or as a list of strings.
#DefaultValue: string | [...string]

#Sort: #enumSort

#ListSpec: {
	// Redeclared from the generated file: CUE references are lexical, so the
	// field used by the condition below must be declared in this struct.
	allowMultiple: bool
	// A list of several default values needs multiple selection. The condition is inside the field value:
	// an `if` around the field would leave the whole struct incomplete until allowMultiple is set.
	defaultValue?: [if !allowMultiple {null | string | list.MaxItems(1)}, _][0]
}
