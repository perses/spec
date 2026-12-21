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

package sql

#PostgresConfig: sslMode?: #enumSSLMode

#Config: {
	driver:   #enumDriver
	host:     !=""
	database: !=""
	// Go only counts a driver config as set when it is not null,
	// so a null config is accepted for a driver other than the selected one.
	if driver != "mysql" {
		mysql?: null
	}
	if driver != "mariadb" {
		mariadb?: null
	}
	if driver != "postgres" {
		postgres?: null
	}
}

#Proxy: {
	kind: "SQLProxy"
	spec: #Config
}
