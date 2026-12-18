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

package http

import "github.com/perses/spec/cue/common"

#AllowedEndpoint: method: "POST" | "PUT" | "PATCH" | "GET" | "DELETE"

#Config: {
	// url is the url of the datasource. It is not the url of the proxy.
	// The Perses server is the proxy, so it needs to know where to redirect the request.
	url: common.#URL
	// Redeclared from the generated file: CUE references are lexical, so the
	// field used by the condition below must be declared in this struct.
	allowHeaders?: [...string]
	if len(*allowHeaders | []) > 0 {
		dropHeaders?: []
	}
}

#Proxy: {
	kind: "HTTPProxy"
	spec: #Config
}
