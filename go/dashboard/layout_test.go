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
	"encoding/json"
	"testing"

	"github.com/perses/spec/go/common"
	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

func TestRepeatVariableAlignmentUnmarshalJSON(t *testing.T) {
	testSuite := []struct {
		title       string
		jason       string
		result      RepeatVariableAlignment
		expectError bool
	}{
		{
			title:  "valid horizontal",
			jason:  `"horizontal"`,
			result: RepeatVariableAlignmentHorizontal,
		},
		{
			title:  "valid vertical",
			jason:  `"vertical"`,
			result: RepeatVariableAlignmentVertical,
		},
		{
			title:       "empty string is rejected",
			jason:       `""`,
			expectError: true,
		},
		{
			title:       "unknown value is rejected",
			jason:       `"diagonal"`,
			expectError: true,
		},
	}
	for _, test := range testSuite {
		t.Run(test.title, func(t *testing.T) {
			var result RepeatVariableAlignment
			err := json.Unmarshal([]byte(test.jason), &result)
			if test.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "unknown repeatVariable.alignment")
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.result, result)
			}
		})
	}
}

func TestRepeatVariableAlignmentUnmarshalYAML(t *testing.T) {
	testSuite := []struct {
		title       string
		yamele      string
		result      RepeatVariableAlignment
		expectError bool
	}{
		{
			title:  "valid horizontal",
			yamele: `horizontal`,
			result: RepeatVariableAlignmentHorizontal,
		},
		{
			title:  "valid vertical",
			yamele: `vertical`,
			result: RepeatVariableAlignmentVertical,
		},
		{
			title:       "empty string is rejected",
			yamele:      `""`,
			expectError: true,
		},
		{
			title:       "unknown value is rejected",
			yamele:      `diagonal`,
			expectError: true,
		},
	}
	for _, test := range testSuite {
		t.Run(test.title, func(t *testing.T) {
			var result RepeatVariableAlignment
			err := yaml.Unmarshal([]byte(test.yamele), &result)
			if test.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "unknown repeatVariable.alignment")
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.result, result)
			}
		})
	}
}

func TestUnmarshalJSONLayout(t *testing.T) {
	validTestSuite := []struct {
		title  string
		jason  string
		result Layout
	}{
		{
			title: "grid layout",
			jason: `
{
  "kind": "Grid",
  "spec": {
    "items": [
      {
        "x": 0,
        "y": 0,
        "width": 3,
        "height": 4,
        "content": { "$ref": "#/panels/gaugeCpuBusy" }
      },
      {
        "x": 3,
        "y": 0,
        "width": 3,
        "height": 4,
        "content": { "$ref": "#/panels/gaugeSystemLoad" }
      }
    ]
  }
}
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeCpuBusy",
								Path: []string{"panels", "gaugeCpuBusy"},
							},
						},
						{
							X:      3,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeSystemLoad",
								Path: []string{"panels", "gaugeSystemLoad"},
							},
						},
					},
				},
			},
		},
		{
			title: "expand layout",
			jason: `
{
  "kind": "Grid",
  "spec": {
    "display": {
      "title": "My Expending Grid",
      "collapse": {
        "open": true
      }
    },
    "items": [
      {
        "x": 0,
        "y": 0,
        "width": 3,
        "height": 4,
        "content": { "$ref": "#/panels/gaugeCpuBusy" }
      },
      {
        "x": 3,
        "y": 0,
        "width": 3,
        "height": 4,
        "content": { "$ref": "#/panels/gaugeSystemLoad" }
      }
    ]
  }
}
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Display: &GridLayoutDisplay{
						Title:    "My Expending Grid",
						Collapse: &GridLayoutCollapse{Open: true},
					},
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeCpuBusy",
								Path: []string{"panels", "gaugeCpuBusy"},
							},
						},
						{
							X:      3,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeSystemLoad",
								Path: []string{"panels", "gaugeSystemLoad"},
							},
						},
					},
				},
			},
		},
		{
			title: "grid layout with visibility",
			jason: `
{
  "kind": "Grid",
  "spec": {
    "display": {
      "title": "Background workers",
      "visibility": {
        "variable": "phase",
        "operator": "notEquals",
        "value": ["PRD"]
      }
    },
    "items": [
      {
        "x": 0,
        "y": 0,
        "width": 3,
        "height": 4,
        "content": { "$ref": "#/panels/gaugeCpuBusy" }
      }
    ]
  }
}
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Display: &GridLayoutDisplay{
						Title:      "Background workers",
						Visibility: &Visibility{Variable: "phase", Operator: VisibilityOperatorNotEquals, Value: []string{"PRD"}},
					},
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeCpuBusy",
								Path: []string{"panels", "gaugeCpuBusy"},
							},
						},
					},
				},
			},
		},
		{
			title: "tabs layout with panel groups",
			jason: `
{
  "kind": "Tabs",
  "spec": {
    "tabs": [
      {
        "name": "overview",
        "display": { "name": "Overview" },
        "layouts": [
          {
            "kind": "Grid",
            "spec": {
              "display": { "title": "CPU" },
              "items": [
                { "x": 0, "y": 0, "width": 6, "height": 4, "content": { "$ref": "#/panels/cpuUsage" } }
              ]
            }
          }
        ]
      },
      {
        "name": "details",
        "layouts": [
          {
            "kind": "Grid",
            "spec": {
              "items": [
                { "x": 0, "y": 0, "width": 12, "height": 6, "content": { "$ref": "#/panels/memoryUsage" } }
              ]
            }
          }
        ]
      }
    ]
  }
}
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:    "overview",
							Display: &common.Display{Name: "Overview"},
							Layouts: []Layout{
								{
									Kind: KindGridLayout,
									Spec: &GridLayoutSpec{
										Display: &GridLayoutDisplay{Title: "CPU"},
										Items: []GridItem{
											{
												X:      0,
												Y:      0,
												Width:  6,
												Height: 4,
												Content: &common.JSONRef{
													Ref:  "#/panels/cpuUsage",
													Path: []string{"panels", "cpuUsage"},
												},
											},
										},
									},
								},
							},
						},
						{
							Name: "details",
							Layouts: []Layout{
								{
									Kind: KindGridLayout,
									Spec: &GridLayoutSpec{
										Items: []GridItem{
											{
												X:      0,
												Y:      0,
												Width:  12,
												Height: 6,
												Content: &common.JSONRef{
													Ref:  "#/panels/memoryUsage",
													Path: []string{"panels", "memoryUsage"},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			title: "tabs layout with empty tabs and defaultTab",
			jason: `
{
  "kind": "Tabs",
  "spec": {
    "tabs": [
      { "name": "first", "layouts": [] },
      { "name": "second", "layouts": [] }
    ],
    "defaultTab": 1
  }
}
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:    "first",
							Layouts: []Layout{},
						},
						{
							Name:    "second",
							Layouts: []Layout{},
						},
					},
					DefaultTab: 1,
				},
			},
		},
		{
			title: "grid item with repeat variable (value only)",
			jason: `
{
  "kind": "Grid",
  "spec": {
    "items": [
      {
        "x": 0,
        "y": 0,
        "width": 12,
        "height": 4,
        "content": { "$ref": "#/panels/panel1" },
        "repeatVariable": { "value": "env" }
      }
    ]
  }
}
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  12,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/panel1",
								Path: []string{"panels", "panel1"},
							},
							RepeatVariable: &RepeatVariable{
								Value: "env",
							},
						},
					},
				},
			},
		},
		{
			title: "grid item with repeat variable (all fields)",
			jason: `
{
  "kind": "Grid",
  "spec": {
    "items": [
      {
        "x": 0,
        "y": 0,
        "width": 12,
        "height": 4,
        "content": { "$ref": "#/panels/panel1" },
        "repeatVariable": { "value": "env", "alignment": "vertical", "maxPer": 2 }
      }
    ]
  }
}
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  12,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/panel1",
								Path: []string{"panels", "panel1"},
							},
							RepeatVariable: &RepeatVariable{
								Value:     "env",
								Alignment: RepeatVariableAlignmentVertical,
								MaxPer:    func() *int { v := 2; return &v }(),
							},
						},
					},
				},
			},
		},
	}
	for _, test := range validTestSuite {
		t.Run(test.title, func(t *testing.T) {
			result := Layout{}
			assert.NoError(t, json.Unmarshal([]byte(test.jason), &result))
			assert.Equal(t, test.result, result)
		})
	}

	errorTestSuite := []struct {
		title    string
		jason    string
		errorMsg string
	}{
		{
			title:    "unknown layout kind",
			jason:    `{"kind": "Unknown", "spec": {"items": []}}`,
			errorMsg: "unknown layout.kind",
		},
		{
			title: "unknown repeatVariable alignment",
			jason: `
			{
			  "kind": "Grid",
			  "spec": {
				"items": [
				  {
					"x": 0, "y": 0, "width": 12, "height": 4,
					"content": { "$ref": "#/panels/p1" },
					"repeatVariable": { "value": "env", "alignment": "diagonal" }
				  }
				]
			  }
			}`,
			errorMsg: "unknown repeatVariable.alignment",
		},
		{
			title: "unknown visibility operator",
			jason: `
			{
			  "kind": "Grid",
			  "spec": {
				"display": {
				  "title": "t",
				  "visibility": { "variable": "phase", "operator": "like", "value": ["DEV"] }
				},
				"items": []
			  }
			}`,
			errorMsg: "unknown visibility.operator",
		},
		{
			title:    "grid item without content",
			jason:    `{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 1, "height": 1}]}}`,
			errorMsg: "layout.spec.items[0].content cannot be empty",
		},
		{
			title:    "grid item with null content",
			jason:    `{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 1, "height": 1, "content": null}]}}`,
			errorMsg: "layout.spec.items[0].content cannot be empty",
		},
		{
			title:    "nested tabs layout inside a tab",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "outer", "layouts": [{"kind": "Tabs", "spec": {"tabs": [{"name": "inner", "layouts": []}]}}]}]}}`,
			errorMsg: "layout.spec.tabs[0].layouts[0]: only Grid layouts are allowed inside a tab, got \"Tabs\"",
		},
		{
			title:    "grid item with null content in a later tab",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "first", "layouts": []}, {"name": "second", "layouts": [{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 1, "height": 1, "content": {"$ref": "#/panels/p1"}}, {"x": 1, "y": 0, "width": 1, "height": 1, "content": null}]}}]}]}}`,
			errorMsg: "layout.spec.tabs[1].layouts[0]: layout.spec.items[1].content cannot be empty",
		},
		{
			title:    "empty tabs list",
			jason:    `{"kind": "Tabs", "spec": {"tabs": []}}`,
			errorMsg: "layout.spec.tabs cannot be empty",
		},
		{
			title:    "missing tabs list",
			jason:    `{"kind": "Tabs", "spec": {}}`,
			errorMsg: "layout.spec.tabs cannot be empty",
		},
		{
			title:    "invalid tab name",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "CPU & Memory", "layouts": []}]}}`,
			errorMsg: "layout.spec.tabs[0].name: \"CPU & Memory\" is not a correct name",
		},
		{
			title:    "empty tab name",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "", "layouts": []}]}}`,
			errorMsg: "layout.spec.tabs[0].name: name cannot be empty",
		},
		{
			title:    "duplicate tab names",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "overview", "layouts": []}, {"name": "overview", "layouts": []}]}}`,
			errorMsg: "layout.spec.tabs[1].name \"overview\" is already used by layout.spec.tabs[0]",
		},
		{
			title:    "defaultTab out of range",
			jason:    `{"kind": "Tabs", "spec": {"defaultTab": 2, "tabs": [{"name": "a", "layouts": []}, {"name": "b", "layouts": []}]}}`,
			errorMsg: "layout.spec.defaultTab must be between 0 and 1, got 2",
		},
		{
			title:    "negative defaultTab",
			jason:    `{"kind": "Tabs", "spec": {"defaultTab": -1, "tabs": [{"name": "a", "layouts": []}]}}`,
			errorMsg: "layout.spec.defaultTab must be between 0 and 0, got -1",
		},
	}
	for _, test := range errorTestSuite {
		t.Run(test.title, func(t *testing.T) {
			result := Layout{}
			err := json.Unmarshal([]byte(test.jason), &result)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), test.errorMsg)
		})
	}
}

func TestUnmarshalYAMLLayout(t *testing.T) {
	validTestSuite := []struct {
		title  string
		yamele string
		result Layout
	}{
		{
			title: "grid layout",
			yamele: `
kind: "Grid"
spec:
  items:
  - x: 0
    y: 0
    width: 3
    height: 4
    content: 
      $ref: "#/panels/gaugeCpuBusy"
  - x: 3
    y: 0
    width: 3
    height: 4
    content: 
      $ref: "#/panels/gaugeSystemLoad"
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeCpuBusy",
								Path: []string{"panels", "gaugeCpuBusy"},
							},
						},
						{
							X:      3,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeSystemLoad",
								Path: []string{"panels", "gaugeSystemLoad"},
							},
						},
					},
				},
			},
		},
		{
			title: "expand layout",
			yamele: `
kind: "Grid"
spec:
  display:
    title: "My Expending Grid"
    collapse:
      open: true
  items:
  - x: 0
    y: 0
    width: 3
    height: 4
    content:
      $ref: "#/panels/gaugeCpuBusy"
  - x: 3
    y: 0
    width: 3
    height: 4
    content:
      $ref: "#/panels/gaugeSystemLoad"
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Display: &GridLayoutDisplay{
						Title:    "My Expending Grid",
						Collapse: &GridLayoutCollapse{Open: true},
					},
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeCpuBusy",
								Path: []string{"panels", "gaugeCpuBusy"},
							},
						},
						{
							X:      3,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeSystemLoad",
								Path: []string{"panels", "gaugeSystemLoad"},
							},
						},
					},
				},
			},
		},
		{
			title: "grid layout with visibility",
			yamele: `
kind: "Grid"
spec:
  display:
    title: "Background workers"
    visibility:
      variable: "phase"
      operator: notEquals
      value: ["PRD"]
  items:
  - x: 0
    y: 0
    width: 3
    height: 4
    content:
      $ref: "#/panels/gaugeCpuBusy"
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Display: &GridLayoutDisplay{
						Title:      "Background workers",
						Visibility: &Visibility{Variable: "phase", Operator: VisibilityOperatorNotEquals, Value: []string{"PRD"}},
					},
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  3,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/gaugeCpuBusy",
								Path: []string{"panels", "gaugeCpuBusy"},
							},
						},
					},
				},
			},
		},
		{
			title: "tabs layout with panel groups",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "overview"
    display:
      name: "Overview"
    layouts:
    - kind: "Grid"
      spec:
        display:
          title: "CPU"
        items:
        - x: 0
          y: 0
          width: 6
          height: 4
          content:
            $ref: "#/panels/cpuUsage"
  - name: "details"
    layouts:
    - kind: "Grid"
      spec:
        items:
        - x: 0
          y: 0
          width: 12
          height: 6
          content:
            $ref: "#/panels/memoryUsage"
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:    "overview",
							Display: &common.Display{Name: "Overview"},
							Layouts: []Layout{
								{
									Kind: KindGridLayout,
									Spec: &GridLayoutSpec{
										Display: &GridLayoutDisplay{Title: "CPU"},
										Items: []GridItem{
											{
												X:      0,
												Y:      0,
												Width:  6,
												Height: 4,
												Content: &common.JSONRef{
													Ref:  "#/panels/cpuUsage",
													Path: []string{"panels", "cpuUsage"},
												},
											},
										},
									},
								},
							},
						},
						{
							Name: "details",
							Layouts: []Layout{
								{
									Kind: KindGridLayout,
									Spec: &GridLayoutSpec{
										Items: []GridItem{
											{
												X:      0,
												Y:      0,
												Width:  12,
												Height: 6,
												Content: &common.JSONRef{
													Ref:  "#/panels/memoryUsage",
													Path: []string{"panels", "memoryUsage"},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			title: "tabs layout with empty tabs and defaultTab",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "first"
    layouts: []
  - name: "second"
    layouts: []
  defaultTab: 1
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:    "first",
							Layouts: []Layout{},
						},
						{
							Name:    "second",
							Layouts: []Layout{},
						},
					},
					DefaultTab: 1,
				},
			},
		},
		{
			title: "grid item with repeat variable (value only)",
			yamele: `
kind: "Grid"
spec:
  items:
  - x: 0
    y: 0
    width: 12
    height: 4
    content:
      $ref: "#/panels/panel1"
    repeatVariable:
      value: env
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  12,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/panel1",
								Path: []string{"panels", "panel1"},
							},
							RepeatVariable: &RepeatVariable{
								Value: "env",
							},
						},
					},
				},
			},
		},
		{
			title: "grid item with repeat variable (all fields)",
			yamele: `
kind: "Grid"
spec:
  items:
  - x: 0
    y: 0
    width: 12
    height: 4
    content:
      $ref: "#/panels/panel1"
    repeatVariable:
      value: env
      alignment: vertical
      maxPer: 2
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Items: []GridItem{
						{
							X:      0,
							Y:      0,
							Width:  12,
							Height: 4,
							Content: &common.JSONRef{
								Ref:  "#/panels/panel1",
								Path: []string{"panels", "panel1"},
							},
							RepeatVariable: &RepeatVariable{
								Value:     "env",
								Alignment: RepeatVariableAlignmentVertical,
								MaxPer:    func() *int { v := 2; return &v }(),
							},
						},
					},
				},
			},
		},
	}
	for _, test := range validTestSuite {
		t.Run(test.title, func(t *testing.T) {
			result := Layout{}
			assert.NoError(t, yaml.Unmarshal([]byte(test.yamele), &result))
			assert.Equal(t, test.result, result)
		})
	}

	errorTestSuite := []struct {
		title    string
		yamele   string
		errorMsg string
	}{
		{
			title:    "unknown layout kind",
			yamele:   "kind: Unknown\nspec:\n  items: []\n",
			errorMsg: "unknown layout.kind",
		},
		{
			title: "unknown repeatVariable alignment",
			yamele: `
kind: "Grid"
spec:
  items:
  - x: 0
    y: 0
    width: 12
    height: 4
    content:
      $ref: "#/panels/p1"
    repeatVariable:
      value: env
      alignment: diagonal
`,
			errorMsg: "unknown repeatVariable.alignment",
		},
		{
			title: "unknown visibility operator",
			yamele: `
kind: "Grid"
spec:
  display:
    title: t
    visibility:
      variable: phase
      operator: like
      value: [DEV]
  items: []
`,
			errorMsg: "unknown visibility.operator",
		},
		{
			title: "grid item without content",
			yamele: `
kind: "Grid"
spec:
  items:
  - x: 0
    y: 0
    width: 1
    height: 1
`,
			errorMsg: "layout.spec.items[0].content cannot be empty",
		},
		{
			title: "grid item with null content",
			yamele: `
kind: "Grid"
spec:
  items:
  - x: 0
    y: 0
    width: 1
    height: 1
    content: null
`,
			errorMsg: "layout.spec.items[0].content cannot be empty",
		},
		{
			title: "nested tabs layout inside a tab",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "outer"
    layouts:
    - kind: "Tabs"
      spec:
        tabs:
        - name: "inner"
          layouts: []
`,
			errorMsg: "layout.spec.tabs[0].layouts[0]: only Grid layouts are allowed inside a tab, got \"Tabs\"",
		},
		{
			title: "grid item with null content in a later tab",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "first"
    layouts: []
  - name: "second"
    layouts:
    - kind: "Grid"
      spec:
        items:
        - x: 0
          y: 0
          width: 1
          height: 1
          content:
            $ref: "#/panels/p1"
        - x: 1
          y: 0
          width: 1
          height: 1
          content: null
`,
			errorMsg: "layout.spec.tabs[1].layouts[0]: layout.spec.items[1].content cannot be empty",
		},
		{
			title: "empty tabs list",
			yamele: `
kind: "Tabs"
spec:
  tabs: []
`,
			errorMsg: "layout.spec.tabs cannot be empty",
		},
		{
			title: "missing tabs list",
			yamele: `
kind: "Tabs"
spec: {}
`,
			errorMsg: "layout.spec.tabs cannot be empty",
		},
		{
			title: "invalid tab name",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "CPU & Memory"
    layouts: []
`,
			errorMsg: "layout.spec.tabs[0].name: \"CPU & Memory\" is not a correct name",
		},
		{
			title: "empty tab name",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: ""
    layouts: []
`,
			errorMsg: "layout.spec.tabs[0].name: name cannot be empty",
		},
		{
			title: "duplicate tab names",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "overview"
    layouts: []
  - name: "overview"
    layouts: []
`,
			errorMsg: "layout.spec.tabs[1].name \"overview\" is already used by layout.spec.tabs[0]",
		},
		{
			title: "defaultTab out of range",
			yamele: `
kind: "Tabs"
spec:
  defaultTab: 2
  tabs:
  - name: "a"
    layouts: []
  - name: "b"
    layouts: []
`,
			errorMsg: "layout.spec.defaultTab must be between 0 and 1, got 2",
		},
		{
			title: "negative defaultTab",
			yamele: `
kind: "Tabs"
spec:
  defaultTab: -1
  tabs:
  - name: "a"
    layouts: []
`,
			errorMsg: "layout.spec.defaultTab must be between 0 and 0, got -1",
		},
	}
	for _, test := range errorTestSuite {
		t.Run(test.title, func(t *testing.T) {
			result := Layout{}
			err := yaml.Unmarshal([]byte(test.yamele), &result)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), test.errorMsg)
		})
	}
}
