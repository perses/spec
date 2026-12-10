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
	"reflect"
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
							Layouts: []GridLayout{
								{
									Kind: KindGridLayout,
									Spec: GridLayoutSpec{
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
							Layouts: []GridLayout{
								{
									Kind: KindGridLayout,
									Spec: GridLayoutSpec{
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
    "defaultTab": "second"
  }
}
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:    "first",
							Layouts: []GridLayout{},
						},
						{
							Name:    "second",
							Layouts: []GridLayout{},
						},
					},
					DefaultTab: new("second"),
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
		{
			title: "grid items wider than 24 columns",
			jason: `{"kind": "Grid", "spec": {"items": [
			  {"x": 0, "y": 0, "width": 24, "height": 4, "content": {"$ref": "#/panels/p1"}},
			  {"x": 20, "y": 4, "width": 40, "height": 4, "content": {"$ref": "#/panels/p2"}}
			]}}`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Items: []GridItem{
						{X: 0, Y: 0, Width: 24, Height: 4, Content: &common.JSONRef{Ref: "#/panels/p1", Path: []string{"panels", "p1"}}},
						{X: 20, Y: 4, Width: 40, Height: 4, Content: &common.JSONRef{Ref: "#/panels/p2", Path: []string{"panels", "p2"}}},
					},
				},
			},
		},
		{
			title: "tab items wider than 24 columns",
			jason: `{"kind": "Tabs", "spec": {"tabs": [{"name": "first", "layouts": [{"kind": "Grid", "spec": {"items": [
			  {"x": 30, "y": 0, "width": 12, "height": 4, "content": {"$ref": "#/panels/p1"}}
			]}}]}]}}`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name: "first",
							Layouts: []GridLayout{{
								Kind: KindGridLayout,
								Spec: GridLayoutSpec{
									Items: []GridItem{{X: 30, Y: 0, Width: 12, Height: 4, Content: &common.JSONRef{Ref: "#/panels/p1", Path: []string{"panels", "p1"}}}},
								},
							}},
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
			errorMsg: "layout.spec.tabs[0].layouts[0].kind must be \"Grid\", got \"Tabs\"",
		},
		{
			title:    "grid item with null content in a later tab",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "first", "layouts": []}, {"name": "second", "layouts": [{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 1, "height": 1, "content": {"$ref": "#/panels/p1"}}, {"x": 1, "y": 0, "width": 1, "height": 1, "content": null}]}}]}]}}`,
			errorMsg: "layout.spec.tabs[1].layouts[0].spec.items[1].content cannot be empty",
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
			title:    "defaultTab not matching any tab",
			jason:    `{"kind": "Tabs", "spec": {"defaultTab": "c", "tabs": [{"name": "a", "layouts": []}, {"name": "b", "layouts": []}]}}`,
			errorMsg: "layout.spec.defaultTab \"c\" does not match the name of any tab",
		},
		{
			title:    "defaultTab as an index",
			jason:    `{"kind": "Tabs", "spec": {"defaultTab": 0, "tabs": [{"name": "a", "layouts": []}]}}`,
			errorMsg: "defaultTab of type string",
		},
		{
			title:    "missing tab layouts",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "a", "layouts": []}, {"name": "b"}]}}`,
			errorMsg: "layout.spec.tabs[1].layouts is required",
		},
		{
			title:    "null tab layouts",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "a", "layouts": null}]}}`,
			errorMsg: "layout.spec.tabs[0].layouts is required",
		},
		{
			title:    "grid item with a zero width",
			jason:    `{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 0, "height": 4, "content": {"$ref": "#/panels/p1"}}]}}`,
			errorMsg: "layout.spec.items[0].width must be strictly positive",
		},
		{
			title:    "grid item with a negative height",
			jason:    `{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 12, "height": -1, "content": {"$ref": "#/panels/p1"}}]}}`,
			errorMsg: "layout.spec.items[0].height must be strictly positive",
		},
		{
			title:    "grid item with a negative x",
			jason:    `{"kind": "Grid", "spec": {"items": [{"x": -1, "y": 0, "width": 12, "height": 4, "content": {"$ref": "#/panels/p1"}}]}}`,
			errorMsg: "layout.spec.items[0].x cannot be negative",
		},
		{
			title:    "grid item with a negative y",
			jason:    `{"kind": "Grid", "spec": {"items": [{"x": 0, "y": -1, "width": 12, "height": 4, "content": {"$ref": "#/panels/p1"}}]}}`,
			errorMsg: "layout.spec.items[0].y cannot be negative",
		},
		{
			title: "tab item with a zero height in a later tab",
			jason: `{"kind": "Tabs", "spec": {"tabs": [
			  {"name": "first", "layouts": []},
			  {"name": "second", "layouts": [{"kind": "Grid", "spec": {"items": [
			    {"x": 0, "y": 0, "width": 24, "height": 4, "content": {"$ref": "#/panels/p1"}},
			    {"x": 0, "y": 4, "width": 12, "height": 0, "content": {"$ref": "#/panels/p2"}}
			  ]}}]}
			]}}`,
			errorMsg: "layout.spec.tabs[1].layouts[0].spec.items[1].height must be strictly positive",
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
							Layouts: []GridLayout{
								{
									Kind: KindGridLayout,
									Spec: GridLayoutSpec{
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
							Layouts: []GridLayout{
								{
									Kind: KindGridLayout,
									Spec: GridLayoutSpec{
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
  defaultTab: "second"
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:    "first",
							Layouts: []GridLayout{},
						},
						{
							Name:    "second",
							Layouts: []GridLayout{},
						},
					},
					DefaultTab: new("second"),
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
		{
			title: "grid items wider than 24 columns",
			yamele: `
kind: "Grid"
spec:
  items:
  - {x: 0, y: 0, width: 24, height: 4, content: {$ref: "#/panels/p1"}}
  - {x: 20, y: 4, width: 40, height: 4, content: {$ref: "#/panels/p2"}}
`,
			result: Layout{
				Kind: KindGridLayout,
				Spec: &GridLayoutSpec{
					Items: []GridItem{
						{X: 0, Y: 0, Width: 24, Height: 4, Content: &common.JSONRef{Ref: "#/panels/p1", Path: []string{"panels", "p1"}}},
						{X: 20, Y: 4, Width: 40, Height: 4, Content: &common.JSONRef{Ref: "#/panels/p2", Path: []string{"panels", "p2"}}},
					},
				},
			},
		},
		{
			title: "tab items wider than 24 columns",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "first"
    layouts:
    - kind: "Grid"
      spec:
        items:
        - {x: 30, y: 0, width: 12, height: 4, content: {$ref: "#/panels/p1"}}
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name: "first",
							Layouts: []GridLayout{{
								Kind: KindGridLayout,
								Spec: GridLayoutSpec{
									Items: []GridItem{{X: 30, Y: 0, Width: 12, Height: 4, Content: &common.JSONRef{Ref: "#/panels/p1", Path: []string{"panels", "p1"}}}},
								},
							}},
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
			errorMsg: "layout.spec.tabs[0].layouts[0].kind must be \"Grid\", got \"Tabs\"",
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
			errorMsg: "layout.spec.tabs[1].layouts[0].spec.items[1].content cannot be empty",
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
			title: "defaultTab not matching any tab",
			yamele: `
kind: "Tabs"
spec:
  defaultTab: "c"
  tabs:
  - name: "a"
    layouts: []
  - name: "b"
    layouts: []
`,
			errorMsg: "layout.spec.defaultTab \"c\" does not match the name of any tab",
		},
		{
			title: "missing tab layouts",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "a"
    layouts: []
  - name: "b"
`,
			errorMsg: "layout.spec.tabs[1].layouts is required",
		},
		{
			title: "grid item with a zero width",
			yamele: `
kind: "Grid"
spec:
  items:
  - {x: 0, y: 0, width: 0, height: 4, content: {$ref: "#/panels/p1"}}
`,
			errorMsg: "layout.spec.items[0].width must be strictly positive",
		},
		{
			title: "grid item with a negative height",
			yamele: `
kind: "Grid"
spec:
  items:
  - {x: 0, y: 0, width: 12, height: -1, content: {$ref: "#/panels/p1"}}
`,
			errorMsg: "layout.spec.items[0].height must be strictly positive",
		},
		{
			title: "grid item with a negative x",
			yamele: `
kind: "Grid"
spec:
  items:
  - {x: -1, y: 0, width: 12, height: 4, content: {$ref: "#/panels/p1"}}
`,
			errorMsg: "layout.spec.items[0].x cannot be negative",
		},
		{
			title: "grid item with a negative y",
			yamele: `
kind: "Grid"
spec:
  items:
  - {x: 0, y: -1, width: 12, height: 4, content: {$ref: "#/panels/p1"}}
`,
			errorMsg: "layout.spec.items[0].y cannot be negative",
		},
		{
			title: "tab item with a zero height in a later tab",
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
        - {x: 0, y: 0, width: 24, height: 4, content: {$ref: "#/panels/p1"}}
        - {x: 0, y: 4, width: 12, height: 0, content: {$ref: "#/panels/p2"}}
`,
			errorMsg: "layout.spec.tabs[1].layouts[0].spec.items[1].height must be strictly positive",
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

func TestGridLayout(t *testing.T) {
	expected := GridLayout{
		Kind: KindGridLayout,
		Spec: GridLayoutSpec{
			Items: []GridItem{{Width: 12, Height: 6, Content: &common.JSONRef{Ref: "#/panels/cpu", Path: []string{"panels", "cpu"}}}},
		},
	}
	t.Run("unmarshal JSON", func(t *testing.T) {
		var result GridLayout
		assert.NoError(t, json.Unmarshal([]byte(`{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 12, "height": 6, "content": {"$ref": "#/panels/cpu"}}]}}`), &result))
		assert.Equal(t, expected, result)
	})
	t.Run("unmarshal YAML", func(t *testing.T) {
		var result GridLayout
		assert.NoError(t, yaml.Unmarshal([]byte(`
kind: "Grid"
spec:
  items:
  - x: 0
    y: 0
    width: 12
    height: 6
    content:
      $ref: "#/panels/cpu"
`), &result))
		assert.Equal(t, expected, result)
	})
	t.Run("marshal JSON as a Grid layout", func(t *testing.T) {
		data, err := json.Marshal(expected)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 12, "height": 6, "content": {"$ref": "#/panels/cpu"}}]}}`, string(data))
	})
	t.Run("marshal with an unset kind writes Grid", func(t *testing.T) {
		withoutKind := GridLayout{Spec: expected.Spec}

		data, err := json.Marshal(withoutKind)
		assert.NoError(t, err)
		var fromJSON GridLayout
		assert.NoError(t, json.Unmarshal(data, &fromJSON))
		assert.Equal(t, expected, fromJSON)

		data, err = yaml.Marshal(withoutKind)
		assert.NoError(t, err)
		var fromYAML GridLayout
		assert.NoError(t, yaml.Unmarshal(data, &fromYAML))
		assert.Equal(t, expected, fromYAML)
	})

	errorTestSuite := []struct {
		title    string
		jason    string
		errorMsg string
	}{
		{
			title:    "missing kind",
			jason:    `{"spec": {"items": []}}`,
			errorMsg: `layout.kind must be "Grid", got ""`,
		},
		{
			title:    "other kind",
			jason:    `{"kind": "Tabs", "spec": {"tabs": []}}`,
			errorMsg: `layout.kind must be "Grid", got "Tabs"`,
		},
		{
			title:    "grid item without content",
			jason:    `{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 1, "height": 1}]}}`,
			errorMsg: "layout.spec.items[0].content cannot be empty",
		},
	}
	for _, test := range errorTestSuite {
		t.Run(test.title, func(t *testing.T) {
			var result GridLayout
			err := json.Unmarshal([]byte(test.jason), &result)
			assert.EqualError(t, err, test.errorMsg)
			var yamlResult GridLayout
			err = yaml.Unmarshal([]byte(test.jason), &yamlResult)
			assert.EqualError(t, err, test.errorMsg)
		})
	}
}

func TestTabLayoutSpec(t *testing.T) {
	cpuGroup := GridLayout{
		Kind: KindGridLayout,
		Spec: GridLayoutSpec{
			Items: []GridItem{{Width: 12, Height: 6, Content: &common.JSONRef{Ref: "#/panels/cpu", Path: []string{"panels", "cpu"}}}},
		},
	}
	expected := TabLayoutSpec{
		Tabs: []TabItem{
			{Name: "overview", Display: &common.Display{Name: "Overview"}, Layouts: []GridLayout{cpuGroup}},
			{Name: "details", Layouts: []GridLayout{}},
		},
		DefaultTab: new("details"),
	}
	jason := `{"defaultTab": "details", "tabs": [{"name": "overview", "display": {"name": "Overview"}, "layouts": [{"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 12, "height": 6, "content": {"$ref": "#/panels/cpu"}}]}}]}, {"name": "details", "layouts": []}]}`

	// A field added to TabLayoutSpec or TabItem must be set here to be covered by the round trips.
	t.Run("fixture sets every field", func(t *testing.T) {
		for _, value := range []any{expected, expected.Tabs[0]} {
			v := reflect.ValueOf(value)
			for i := range v.NumField() {
				assert.False(t, v.Field(i).IsZero(), "%s.%s is not set in the fixture", v.Type().Name(), v.Type().Field(i).Name)
			}
		}
	})

	t.Run("unmarshal and marshal JSON", func(t *testing.T) {
		var result TabLayoutSpec
		assert.NoError(t, json.Unmarshal([]byte(jason), &result))
		assert.Equal(t, expected, result)
		data, err := json.Marshal(result)
		assert.NoError(t, err)
		assert.JSONEq(t, jason, string(data))
	})
	t.Run("unmarshal and marshal YAML", func(t *testing.T) {
		// JSON is valid YAML.
		var result TabLayoutSpec
		assert.NoError(t, yaml.Unmarshal([]byte(jason), &result))
		assert.Equal(t, expected, result)
		data, err := yaml.Marshal(result)
		assert.NoError(t, err)
		var roundTripped TabLayoutSpec
		assert.NoError(t, yaml.Unmarshal(data, &roundTripped))
		assert.Equal(t, expected, roundTripped)
	})
	t.Run("null defaultTab is unset and omitted", func(t *testing.T) {
		want := TabLayoutSpec{Tabs: []TabItem{{Name: "a", Layouts: []GridLayout{}}}}
		in := `{"defaultTab": null, "tabs": [{"name": "a", "layouts": []}]}`

		var fromJSON TabLayoutSpec
		assert.NoError(t, json.Unmarshal([]byte(in), &fromJSON))
		assert.Equal(t, want, fromJSON)
		var fromYAML TabLayoutSpec
		assert.NoError(t, yaml.Unmarshal([]byte(in), &fromYAML))
		assert.Equal(t, want, fromYAML)

		data, err := json.Marshal(fromJSON)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"tabs": [{"name": "a", "layouts": []}]}`, string(data))
	})
	t.Run("marshal a tab without layouts as an empty list", func(t *testing.T) {
		spec := TabLayoutSpec{Tabs: []TabItem{{Name: "empty"}}}
		want := TabLayoutSpec{Tabs: []TabItem{{Name: "empty", Layouts: []GridLayout{}}}}

		data, err := json.Marshal(spec)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"tabs": [{"name": "empty", "layouts": []}]}`, string(data))
		var fromJSON TabLayoutSpec
		assert.NoError(t, json.Unmarshal(data, &fromJSON))
		assert.Equal(t, want, fromJSON)

		data, err = yaml.Marshal(spec)
		assert.NoError(t, err)
		var fromYAML TabLayoutSpec
		assert.NoError(t, yaml.Unmarshal(data, &fromYAML))
		assert.Equal(t, want, fromYAML)
	})

	errorTestSuite := []struct {
		title    string
		jason    string
		errorMsg string
	}{
		{
			title:    "empty tabs list",
			jason:    `{"tabs": []}`,
			errorMsg: "layout.spec.tabs cannot be empty",
		},
		{
			title:    "invalid tab name",
			jason:    `{"tabs": [{"name": "CPU & Memory", "layouts": []}]}`,
			errorMsg: `layout.spec.tabs[0].name: "CPU & Memory" is not a correct name. It should match the regexp: ^[a-zA-Z0-9_.-]+$`,
		},
		{
			title:    "duplicate tab names",
			jason:    `{"tabs": [{"name": "a", "layouts": []}, {"name": "a", "layouts": []}]}`,
			errorMsg: `layout.spec.tabs[1].name "a" is already used by layout.spec.tabs[0]`,
		},
		{
			title:    "missing tab layouts",
			jason:    `{"tabs": [{"name": "a"}]}`,
			errorMsg: "layout.spec.tabs[0].layouts is required, use an empty list for a tab without panel groups",
		},
		{
			title:    "nested tabs layout",
			jason:    `{"tabs": [{"name": "a", "layouts": [{"kind": "Tabs", "spec": {"tabs": []}}]}]}`,
			errorMsg: `layout.spec.tabs[0].layouts[0].kind must be "Grid", got "Tabs"`,
		},
		{
			title:    "grid item without content",
			jason:    `{"tabs": [{"name": "a", "layouts": []}, {"name": "b", "layouts": [{"kind": "Grid", "spec": {"items": []}}, {"kind": "Grid", "spec": {"items": [{"x": 0, "y": 0, "width": 1, "height": 1}]}}]}]}`,
			errorMsg: "layout.spec.tabs[1].layouts[1].spec.items[0].content cannot be empty",
		},
		{
			title:    "unknown defaultTab",
			jason:    `{"defaultTab": "b", "tabs": [{"name": "a", "layouts": []}]}`,
			errorMsg: `layout.spec.defaultTab "b" does not match the name of any tab`,
		},
		{
			title:    "empty defaultTab",
			jason:    `{"defaultTab": "", "tabs": [{"name": "a", "layouts": []}]}`,
			errorMsg: "layout.spec.defaultTab cannot be empty, omit it to show the first tab",
		},
	}
	for _, test := range errorTestSuite {
		t.Run(test.title, func(t *testing.T) {
			var result TabLayoutSpec
			assert.EqualError(t, json.Unmarshal([]byte(test.jason), &result), test.errorMsg)
			var yamlResult TabLayoutSpec
			assert.EqualError(t, yaml.Unmarshal([]byte(test.jason), &yamlResult), test.errorMsg)
		})
	}

	// Errors must not expose the internal decoding types.
	jsonTypeErrorTestSuite := []struct {
		title    string
		jason    string
		errorMsg string
	}{
		{
			title:    "defaultTab as an index",
			jason:    `{"defaultTab": 0, "tabs": [{"name": "a", "layouts": []}]}`,
			errorMsg: "json: cannot unmarshal number into Go struct field TabLayoutSpec.defaultTab of type string",
		},
		{
			title:    "tab name as a number",
			jason:    `{"tabs": [{"name": 1, "layouts": []}]}`,
			errorMsg: "json: cannot unmarshal number into Go struct field TabLayoutSpec.tabs.0.name of type string",
		},
		{
			title:    "tabs as an object",
			jason:    `{"tabs": {}}`,
			errorMsg: "json: cannot unmarshal object into Go struct field TabLayoutSpec.tabs of type []dashboard.TabItem",
		},
		{
			title:    "layout as a number",
			jason:    `{"tabs": [{"name": "a", "layouts": [1]}]}`,
			errorMsg: "json: cannot unmarshal number into Go value of type dashboard.GridLayout",
		},
		{
			title:    "grid item position as a string",
			jason:    `{"tabs": [{"name": "a", "layouts": [{"kind": "Grid", "spec": {"items": [{"x": "0"}]}}]}]}`,
			errorMsg: "json: cannot unmarshal string into Go struct field GridLayout.spec.items.0.x of type int",
		},
	}
	for _, test := range jsonTypeErrorTestSuite {
		t.Run(test.title, func(t *testing.T) {
			var result TabLayoutSpec
			assert.EqualError(t, json.Unmarshal([]byte(test.jason), &result), test.errorMsg)
		})
	}
}
