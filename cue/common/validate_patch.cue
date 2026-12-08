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

// NB: This file holds the CUE counterpart of the validation functions of validate.go, which `cue get go` cannot
// translate. Keep it in sync with the Go side.

package common

import "strings"

// #ID is a name used as an identifier, with the same rules as ValidateID.
#ID: =~"^[a-zA-Z0-9_.-]+$" & !~"\\.\\." & !~"^\\." & !~"\\.$" & strings.MaxRunes(75)
