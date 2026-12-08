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
			title: "basic tabs layout",
			jason: `
{
  "kind": "Tabs",
  "spec": {
    "tabs": [
      {
        "name": "Overview",
        "items": [
          {
            "x": 0,
            "y": 0,
            "width": 6,
            "height": 4,
            "content": { "$ref": "#/panels/cpuUsage" }
          }
        ]
      },
      {
        "name": "Details",
        "items": [
          {
            "x": 0,
            "y": 0,
            "width": 12,
            "height": 6,
            "content": { "$ref": "#/panels/memoryUsage" }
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
							Name: "Overview",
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
						{
							Name: "Details",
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
		{
			title: "tabs layout with display and collapse",
			jason: `
{
  "kind": "Tabs",
  "spec": {
    "display": {
      "title": "My Tab Group",
      "collapse": {
        "open": true
      }
    },
    "tabs": [
      {
        "name": "Tab One",
        "items": [
          {
            "x": 0,
            "y": 0,
            "width": 6,
            "height": 4,
            "content": { "$ref": "#/panels/panel1" }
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
					Display: &TabLayoutDisplay{
						Title:    "My Tab Group",
						Collapse: &GridLayoutCollapse{Open: true},
					},
					Tabs: []TabItem{
						{
							Name: "Tab One",
							Items: []GridItem{
								{
									X:      0,
									Y:      0,
									Width:  6,
									Height: 4,
									Content: &common.JSONRef{
										Ref:  "#/panels/panel1",
										Path: []string{"panels", "panel1"},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			title: "tabs layout with defaultTab",
			jason: `
{
  "kind": "Tabs",
  "spec": {
    "tabs": [
      {
        "name": "First",
        "items": []
      },
      {
        "name": "Second",
        "items": []
      }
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
							Name:  "First",
							Items: []GridItem{},
						},
						{
							Name:  "Second",
							Items: []GridItem{},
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
			jason: `{"kind": "Tabs", "spec": {"tabs": [{"name": "first", "items": [
			  {"x": 30, "y": 0, "width": 12, "height": 4, "content": {"$ref": "#/panels/p1"}}
			]}]}}`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:  "first",
							Items: []GridItem{{X: 30, Y: 0, Width: 12, Height: 4, Content: &common.JSONRef{Ref: "#/panels/p1", Path: []string{"panels", "p1"}}}},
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
			title:    "tab item without content",
			jason:    `{"kind": "Tabs", "spec": {"tabs": [{"name": "t", "items": [{"x": 0, "y": 0, "width": 1, "height": 1}]}]}}`,
			errorMsg: "layout.spec.tabs[0].items[0].content cannot be empty",
		},
		{
			title: "tab item with null content in a later tab",
			jason: `
			{
			  "kind": "Tabs",
			  "spec": {
				"tabs": [
				  { "name": "first", "items": [] },
				  {
					"name": "second",
					"items": [
					  { "x": 0, "y": 0, "width": 1, "height": 1, "content": { "$ref": "#/panels/p1" } },
					  { "x": 1, "y": 0, "width": 1, "height": 1, "content": null }
					]
				  }
				]
			  }
			}`,
			errorMsg: "layout.spec.tabs[1].items[1].content cannot be empty",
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
			  {"name": "first", "items": []},
			  {"name": "second", "items": [
			    {"x": 0, "y": 0, "width": 24, "height": 4, "content": {"$ref": "#/panels/p1"}},
			    {"x": 0, "y": 4, "width": 12, "height": 0, "content": {"$ref": "#/panels/p2"}}
			  ]}
			]}}`,
			errorMsg: "layout.spec.tabs[1].items[1].height must be strictly positive",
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
			title: "basic tabs layout",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "Overview"
    items:
    - x: 0
      y: 0
      width: 6
      height: 4
      content:
        $ref: "#/panels/cpuUsage"
  - name: "Details"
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
							Name: "Overview",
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
						{
							Name: "Details",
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
		{
			title: "tabs layout with display and collapse",
			yamele: `
kind: "Tabs"
spec:
  display:
    title: "My Tab Group"
    collapse:
      open: true
  tabs:
  - name: "Tab One"
    items:
    - x: 0
      y: 0
      width: 6
      height: 4
      content:
        $ref: "#/panels/panel1"
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Display: &TabLayoutDisplay{
						Title:    "My Tab Group",
						Collapse: &GridLayoutCollapse{Open: true},
					},
					Tabs: []TabItem{
						{
							Name: "Tab One",
							Items: []GridItem{
								{
									X:      0,
									Y:      0,
									Width:  6,
									Height: 4,
									Content: &common.JSONRef{
										Ref:  "#/panels/panel1",
										Path: []string{"panels", "panel1"},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			title: "tabs layout with defaultTab",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "First"
    items: []
  - name: "Second"
    items: []
  defaultTab: 1
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:  "First",
							Items: []GridItem{},
						},
						{
							Name:  "Second",
							Items: []GridItem{},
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
    items:
    - {x: 30, y: 0, width: 12, height: 4, content: {$ref: "#/panels/p1"}}
`,
			result: Layout{
				Kind: KindTabLayout,
				Spec: &TabLayoutSpec{
					Tabs: []TabItem{
						{
							Name:  "first",
							Items: []GridItem{{X: 30, Y: 0, Width: 12, Height: 4, Content: &common.JSONRef{Ref: "#/panels/p1", Path: []string{"panels", "p1"}}}},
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
			title: "tab item without content",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "t"
    items:
    - x: 0
      y: 0
      width: 1
      height: 1
`,
			errorMsg: "layout.spec.tabs[0].items[0].content cannot be empty",
		},
		{
			title: "tab item with null content in a later tab",
			yamele: `
kind: "Tabs"
spec:
  tabs:
  - name: "first"
    items: []
  - name: "second"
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
			errorMsg: "layout.spec.tabs[1].items[1].content cannot be empty",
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
    items: []
  - name: "second"
    items:
    - {x: 0, y: 0, width: 24, height: 4, content: {$ref: "#/panels/p1"}}
    - {x: 0, y: 4, width: 12, height: 0, content: {$ref: "#/panels/p2"}}
`,
			errorMsg: "layout.spec.tabs[1].items[1].height must be strictly positive",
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
