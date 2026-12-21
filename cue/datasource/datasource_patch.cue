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

package datasource

import (
	"github.com/perses/spec/cue/common"
	"github.com/perses/spec/cue/datasource/proxy/sql"
	"github.com/perses/spec/cue/datasource/proxy/http"
)

#SQLDatasourceSpec: {proxy: sql.#Proxy}

// Go only counts a connection as configured when directUrl is not empty or proxy is not null,
// so a null proxy or an empty directUrl is accepted next to the other connection.
#HTTPDatasourceSpec: {
	directUrl: common.#URL
	proxy?:    null
} | {
	directUrl?: ""
	proxy:      http.#Proxy
}
