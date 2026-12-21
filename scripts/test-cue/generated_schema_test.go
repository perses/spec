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

package testcue

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/perses/spec/go/common"
	"github.com/perses/spec/go/dashboard"
	"github.com/perses/spec/go/dashboard/variable"
	"github.com/perses/spec/go/datasource"
	httpproxy "github.com/perses/spec/go/datasource/proxy/http"
	sqlproxy "github.com/perses/spec/go/datasource/proxy/sql"
	"github.com/perses/spec/go/module"
)

func TestGeneratedSchemaValidation(t *testing.T) {
	cue := cueCommand(t)
	tests := []struct {
		name, pkg, def, input string
		target                any
		valid                 bool
	}{
		{"reference with hash", "common", "#JSONRef", `{"$ref":"#/spec/panels/p"}`, &common.JSONRef{}, true},
		{"reference without hash", "common", "#JSONRef", `{"$ref":"/spec/panels/p"}`, &common.JSONRef{}, true},
		{"invalid reference", "common", "#JSONRef", `{"$ref":"#/spec//p"}`, &common.JSONRef{}, false},
		{"annotation", "dashboard", "#AnnotationSpec", `{"display":{"name":"event"},"plugin":{"kind":"Example","spec":{}}}`, &dashboard.AnnotationSpec{}, true},
		{"empty annotation name", "dashboard", "#AnnotationSpec", `{"display":{"name":""},"plugin":{"kind":"Example","spec":{}}}`, &dashboard.AnnotationSpec{}, false},
		{"dashboard annotations", "dashboard", "#Spec", `{"panels":{},"layouts":[],"annotations":[{"display":{"name":"event"},"plugin":{"kind":"Example","spec":{}}}]}`, &dashboard.Spec{}, true},
		{"dashboard invalid annotation", "dashboard", "#Spec", `{"panels":{},"layouts":[],"annotations":[{"display":{"name":""},"plugin":{"kind":"Example","spec":{}}}]}`, &dashboard.Spec{}, false},
		{"http direct", "datasource", "#HTTPDatasourceSpec", `{"directUrl":"http://localhost:8080"}`, &datasource.HTTPDatasourceSpec{}, true},
		{"http both modes", "datasource", "#HTTPDatasourceSpec", `{"directUrl":"http://localhost:8080","proxy":{"kind":"HTTPProxy","spec":{"url":"http://localhost:8081"}}}`, &datasource.HTTPDatasourceSpec{}, false},
		{"http neither mode", "datasource", "#HTTPDatasourceSpec", `{}`, &datasource.HTTPDatasourceSpec{}, false},
		{"http direct with null proxy", "datasource", "#HTTPDatasourceSpec", `{"directUrl":"http://localhost:8080","proxy":null}`, &datasource.HTTPDatasourceSpec{}, true},
		{"http proxy with empty direct url", "datasource", "#HTTPDatasourceSpec", `{"directUrl":"","proxy":{"kind":"HTTPProxy","spec":{"url":"http://localhost:8081"}}}`, &datasource.HTTPDatasourceSpec{}, true},
		{"http empty direct url with null proxy", "datasource", "#HTTPDatasourceSpec", `{"directUrl":"","proxy":null}`, &datasource.HTTPDatasourceSpec{}, false},
		{"headers allow only", "datasource/proxy/http", "#Config", `{"url":"http://localhost","allowHeaders":["Accept"],"dropHeaders":[]}`, &httpproxy.Config{}, true},
		{"headers drop only", "datasource/proxy/http", "#Config", `{"url":"http://localhost","allowHeaders":[],"dropHeaders":["Origin"]}`, &httpproxy.Config{}, true},
		{"headers conflict", "datasource/proxy/http", "#Config", `{"url":"http://localhost","allowHeaders":["Accept"],"dropHeaders":["Origin"]}`, &httpproxy.Config{}, false},
		{"http method", "datasource/proxy/http", "#AllowedEndpoint", `{"endpointPattern":"/api/.*","method":"POST"}`, &httpproxy.AllowedEndpoint{}, true},
		{"bad http method", "datasource/proxy/http", "#AllowedEndpoint", `{"endpointPattern":"/api/.*","method":"HEAD"}`, &httpproxy.AllowedEndpoint{}, false},
		{"mariadb config", "datasource/proxy/sql", "#Config", `{"driver":"mariadb","host":"localhost","database":"db","mariadb":{"maxAllowedPacket":1024}}`, &sqlproxy.Config{}, true},
		{"wrong driver config", "datasource/proxy/sql", "#Config", `{"driver":"postgres","host":"localhost","database":"db","mariadb":{}}`, &sqlproxy.Config{}, false},
		{"missing sql host", "datasource/proxy/sql", "#Config", `{"driver":"mysql","host":"","database":"db"}`, &sqlproxy.Config{}, false},
		{"fractional max connections", "datasource/proxy/sql", "#PostgresConfig", `{"maxConns":1.5}`, &sqlproxy.PostgresConfig{}, false},
		{"out of range max connections", "datasource/proxy/sql", "#PostgresConfig", `{"maxConns":2147483648}`, &sqlproxy.PostgresConfig{}, false},
		{"module legacy fields", "module", "#Module", `{"schemasPath":"schemas","moduleName":"name","moduleOrg":"org","plugins":[{"kind":"Panel","spec":{"name":"panel"}}]}`, &module.Module{}, true},
		{"module invalid kind", "module", "#Module", `{"schemasPath":"schemas","plugins":[{"kind":"Unknown","spec":{"name":"panel"}}]}`, &module.Module{}, false},
		{"module several plugins", "module", "#Module", `{"schemasPath":"schemas","plugins":[{"kind":"Panel","spec":{"name":"panel"}},{"kind":"Variable","spec":{"name":"variable"}}]}`, &module.Module{}, true},
		{"module without plugin", "module", "#Module", `{"schemasPath":"schemas","plugins":[]}`, &module.Module{}, false},
		{"dashboard null display", "dashboard", "#Spec", `{"display":null,"panels":{},"layouts":[]}`, &dashboard.Spec{}, true},
		{"dashboard null panel", "dashboard", "#Spec", `{"panels":{"p":null},"layouts":[]}`, &dashboard.Spec{}, false},
		{"text variable", "dashboard", "#Variable", `{"kind":"TextVariable","spec":{"name":"v","value":"x"}}`, &dashboard.Variable{}, true},
		{"unknown variable kind", "dashboard", "#Variable", `{"kind":"Unknown","spec":{"name":"v","value":"x"}}`, &dashboard.Variable{}, false},
		{"list default value", "dashboard/variable", "#ListSpec", `{"defaultValue":"a","allowAllValue":false,"allowMultiple":false,"plugin":{"kind":"Example","spec":{}}}`, &variable.ListSpec{}, true},
		{"list default values", "dashboard/variable", "#ListSpec", `{"defaultValue":["a","b"],"allowAllValue":false,"allowMultiple":true,"plugin":{"kind":"Example","spec":{}}}`, &variable.ListSpec{}, true},
		{"invalid list default value", "dashboard/variable", "#ListSpec", `{"defaultValue":1,"allowAllValue":false,"allowMultiple":false,"plugin":{"kind":"Example","spec":{}}}`, &variable.ListSpec{}, false},
		// The cases below go through dashboard.Variable: unmarshalling variable.ListSpec alone does not run its validation.
		{"list default values without multiple selection", "dashboard", "#Variable", `{"kind":"ListVariable","spec":{"name":"v","defaultValue":["a","b"],"allowAllValue":false,"allowMultiple":false,"plugin":{"kind":"Example","spec":{}}}}`, &dashboard.Variable{}, false},
		{"list single default value without multiple selection", "dashboard", "#Variable", `{"kind":"ListVariable","spec":{"name":"v","defaultValue":["a"],"allowAllValue":false,"allowMultiple":false,"plugin":{"kind":"Example","spec":{}}}}`, &dashboard.Variable{}, true},
		{"list default values with multiple selection", "dashboard", "#Variable", `{"kind":"ListVariable","spec":{"name":"v","defaultValue":["a","b"],"allowAllValue":false,"allowMultiple":true,"plugin":{"kind":"Example","spec":{}}}}`, &dashboard.Variable{}, true},
		{"postgres null prepare threshold", "datasource/proxy/sql", "#PostgresConfig", `{"prepareThreshold":null}`, &sqlproxy.PostgresConfig{}, true},
		{"mysql null config", "datasource/proxy/sql", "#Config", `{"driver":"mysql","host":"localhost","database":"db","mysql":null}`, &sqlproxy.Config{}, true},
		{"null postgres config with mysql driver", "datasource/proxy/sql", "#Config", `{"driver":"mysql","host":"localhost","database":"db","postgres":null}`, &sqlproxy.Config{}, true},
		{"null mysql config with postgres driver", "datasource/proxy/sql", "#Config", `{"driver":"postgres","host":"localhost","database":"db","mysql":null}`, &sqlproxy.Config{}, true},
		{"postgres config with mysql driver", "datasource/proxy/sql", "#Config", `{"driver":"mysql","host":"localhost","database":"db","postgres":{}}`, &sqlproxy.Config{}, false},
		{"mysql config with postgres driver", "datasource/proxy/sql", "#Config", `{"driver":"postgres","host":"localhost","database":"db","mysql":{}}`, &sqlproxy.Config{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			goErr := json.Unmarshal([]byte(tc.input), tc.target)
			cmd := exec.Command(cue, "vet", "./"+tc.pkg, "-d", tc.def, "json:", "-")
			cmd.Dir = schemasDir
			cmd.Stdin = strings.NewReader(tc.input)
			output, cueErr := cmd.CombinedOutput()
			if tc.valid {
				if goErr != nil || cueErr != nil {
					t.Fatalf("Go error: %v; CUE error: %v\n%s", goErr, cueErr, output)
				}
			} else if goErr == nil || cueErr == nil {
				t.Fatalf("expected both validators to reject input; Go error: %v; CUE error: %v\n%s", goErr, cueErr, output)
			}
		})
	}
}
