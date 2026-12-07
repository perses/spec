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
	"fmt"

	"github.com/perses/spec/go/common"
	"gopkg.in/yaml.v3"
)

type LayoutKind string

const (
	KindGridLayout LayoutKind = "Grid"
	KindTabLayout  LayoutKind = "Tabs"
)

var layoutKindMap = map[LayoutKind]bool{
	KindGridLayout: true,
	KindTabLayout:  true,
}

func (k *LayoutKind) UnmarshalJSON(data []byte) error {
	var tmp LayoutKind
	type plain LayoutKind
	if err := json.Unmarshal(data, (*plain)(&tmp)); err != nil {
		return err
	}
	if err := (&tmp).validate(); err != nil {
		return err
	}
	*k = tmp
	return nil
}

func (k *LayoutKind) UnmarshalYAML(unmarshal func(any) error) error {
	var tmp LayoutKind
	type plain LayoutKind
	if err := unmarshal((*plain)(&tmp)); err != nil {
		return err
	}
	if err := (&tmp).validate(); err != nil {
		return err
	}
	*k = tmp
	return nil
}

func (k *LayoutKind) validate() error {
	if len(*k) == 0 {
		return fmt.Errorf("layout.kind cannot be empty")
	}
	if _, ok := layoutKindMap[*k]; !ok {
		return fmt.Errorf("unknown layout.kind %q used", *k)
	}
	return nil
}

type RepeatVariableAlignment string

const (
	RepeatVariableAlignmentHorizontal RepeatVariableAlignment = "horizontal"
	RepeatVariableAlignmentVertical   RepeatVariableAlignment = "vertical"
)

var repeatVariableAlignmentMap = map[RepeatVariableAlignment]bool{
	RepeatVariableAlignmentHorizontal: true,
	RepeatVariableAlignmentVertical:   true,
}

func (a *RepeatVariableAlignment) UnmarshalJSON(data []byte) error {
	var tmp RepeatVariableAlignment
	type plain RepeatVariableAlignment
	if err := json.Unmarshal(data, (*plain)(&tmp)); err != nil {
		return err
	}
	if err := (&tmp).validate(); err != nil {
		return err
	}
	*a = tmp
	return nil
}

func (a *RepeatVariableAlignment) UnmarshalYAML(unmarshal func(any) error) error {
	var tmp RepeatVariableAlignment
	type plain RepeatVariableAlignment
	if err := unmarshal((*plain)(&tmp)); err != nil {
		return err
	}
	if err := (&tmp).validate(); err != nil {
		return err
	}
	*a = tmp
	return nil
}

func (a *RepeatVariableAlignment) validate() error {
	if _, ok := repeatVariableAlignmentMap[*a]; !ok {
		return fmt.Errorf("unknown repeatVariable.alignment %q used", *a)
	}
	return nil
}

type RepeatVariable struct {
	Value     string                  `json:"value" yaml:"value"`
	MaxPer    *int                    `json:"maxPer,omitempty" yaml:"maxPer,omitempty"`
	Alignment RepeatVariableAlignment `json:"alignment,omitempty" yaml:"alignment,omitempty"`
}

type GridItem struct {
	X              int             `json:"x" yaml:"x"`
	Y              int             `json:"y" yaml:"y"`
	Width          int             `json:"width" yaml:"width"`
	Height         int             `json:"height" yaml:"height"`
	Content        *common.JSONRef `json:"content" yaml:"content"`
	RepeatVariable *RepeatVariable `json:"repeatVariable,omitempty" yaml:"repeatVariable,omitempty"`
}

type GridLayoutCollapse struct {
	Open bool `json:"open" yaml:"open"`
}

type VisibilityOperator string

const (
	VisibilityOperatorEquals     VisibilityOperator = "equals"
	VisibilityOperatorNotEquals  VisibilityOperator = "notEquals"
	VisibilityOperatorMatches    VisibilityOperator = "matches"
	VisibilityOperatorNotMatches VisibilityOperator = "notMatches"
)

var visibilityOperatorMap = map[VisibilityOperator]bool{
	VisibilityOperatorEquals:     true,
	VisibilityOperatorNotEquals:  true,
	VisibilityOperatorMatches:    true,
	VisibilityOperatorNotMatches: true,
}

func (o *VisibilityOperator) UnmarshalJSON(data []byte) error {
	var tmp VisibilityOperator
	type plain VisibilityOperator
	if err := json.Unmarshal(data, (*plain)(&tmp)); err != nil {
		return err
	}
	if err := (&tmp).validate(); err != nil {
		return err
	}
	*o = tmp
	return nil
}

func (o *VisibilityOperator) UnmarshalYAML(unmarshal func(any) error) error {
	var tmp VisibilityOperator
	type plain VisibilityOperator
	if err := unmarshal((*plain)(&tmp)); err != nil {
		return err
	}
	if err := (&tmp).validate(); err != nil {
		return err
	}
	*o = tmp
	return nil
}

func (o *VisibilityOperator) validate() error {
	if _, ok := visibilityOperatorMap[*o]; !ok {
		return fmt.Errorf("unknown visibility.operator %q used", *o)
	}
	return nil
}

// Visibility shows the layout only when the variable matches.
// equals and notEquals compare values. matches and notMatches use anchored Go regexps.
type Visibility struct {
	Variable string `json:"variable" yaml:"variable"`
	// Defaults to equals.
	Operator VisibilityOperator `json:"operator,omitempty" yaml:"operator,omitempty"`
	Value    []string           `json:"value" yaml:"value"`
}

type GridLayoutDisplay struct {
	Title string `json:"title" yaml:"title"`
	// If Collapse is defined, the grid layout will be rendered in a collapsible group.
	// If not defined, the grid layout will be rendered expanded without the ability to collapse it.
	Collapse *GridLayoutCollapse `json:"collapse,omitempty" yaml:"collapse,omitempty"`
	// If Visibility is defined, the grid layout is only rendered (and queried) when it matches.
	Visibility *Visibility `json:"visibility,omitempty" yaml:"visibility,omitempty"`
}

type GridLayoutSpec struct {
	Display        *GridLayoutDisplay `json:"display,omitempty" yaml:"display,omitempty"`
	Items          []GridItem         `json:"items" yaml:"items"`
	RepeatVariable string             `json:"repeatVariable,omitempty" yaml:"repeatVariable,omitempty"`
}

// GridLayout is a layout that can only be of kind Grid. It has the same JSON/YAML representation as a Layout of
// kind Grid, and is used where no other kind of layout is allowed, such as inside a tab.
type GridLayout struct {
	Kind LayoutKind     `json:"kind" yaml:"kind"`
	Spec GridLayoutSpec `json:"spec" yaml:"spec"`
}

func (g *GridLayout) UnmarshalJSON(data []byte) error {
	type plain GridLayout
	var tmp plain
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	return g.set(GridLayout(tmp))
}

func (g *GridLayout) UnmarshalYAML(unmarshal func(any) error) error {
	type plain GridLayout
	var tmp plain
	if err := unmarshal(&tmp); err != nil {
		return err
	}
	return g.set(GridLayout(tmp))
}

func (g *GridLayout) set(tmp GridLayout) error {
	if tmp.Kind != KindGridLayout {
		return fmt.Errorf("layout.kind must be %q, got %q", KindGridLayout, tmp.Kind)
	}
	if err := validateGridItems(tmp.Spec.Items, "layout.spec.items"); err != nil {
		return err
	}
	*g = tmp
	return nil
}

type TabItem struct {
	Name    string          `json:"name" yaml:"name"`
	Display *common.Display `json:"display,omitempty" yaml:"display,omitempty"`
	// Only Grid layouts are allowed inside a tab.
	Layouts []GridLayout `json:"layouts" yaml:"layouts"`
}

type TabLayoutSpec struct {
	Tabs []TabItem `json:"tabs" yaml:"tabs"`
	// Name of the tab to show by default. Defaults to the first tab.
	DefaultTab string `json:"defaultTab,omitempty" yaml:"defaultTab,omitempty"`
}

type LayoutSpec any

type tmpDashboardLayout struct {
	Kind LayoutKind     `json:"kind" yaml:"kind"`
	Spec map[string]any `json:"spec" yaml:"spec"`
}

type Layout struct {
	Kind LayoutKind `json:"kind" yaml:"kind"`
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	Spec LayoutSpec `json:"spec" yaml:"spec"`
}

func (d *Layout) UnmarshalJSON(data []byte) error {
	jsonUnmarshalFunc := func(panel any) error {
		return json.Unmarshal(data, panel)
	}
	return d.unmarshal(jsonUnmarshalFunc, json.Marshal, json.Unmarshal)
}

func (d *Layout) UnmarshalYAML(unmarshal func(any) error) error {
	return d.unmarshal(unmarshal, yaml.Marshal, yaml.Unmarshal)
}

func (d *Layout) unmarshal(unmarshal func(any) error, staticMarshal func(any) ([]byte, error), staticUnmarshal func([]byte, any) error) error {
	var tmpLayout tmpDashboardLayout
	if err := unmarshal(&tmpLayout); err != nil {
		return err
	}
	d.Kind = tmpLayout.Kind

	if len(tmpLayout.Kind) == 0 {
		return fmt.Errorf("variable.kind cannot be empty")
	}

	rawParameter, err := staticMarshal(tmpLayout.Spec)
	if err != nil {
		return err
	}
	switch tmpLayout.Kind {
	case KindGridLayout:
		spec := &GridLayoutSpec{}
		if err := staticUnmarshal(rawParameter, spec); err != nil {
			return err
		}
		if err := validateGridItems(spec.Items, "layout.spec.items"); err != nil {
			return err
		}
		d.Spec = spec
	case KindTabLayout:
		spec, err := unmarshalTabLayoutSpec(rawParameter, staticMarshal, staticUnmarshal)
		if err != nil {
			return err
		}
		d.Spec = spec
	}
	return nil
}

func unmarshalTabLayoutSpec(raw []byte, staticMarshal func(any) ([]byte, error), staticUnmarshal func([]byte, any) error) (*TabLayoutSpec, error) {
	type tmpTabItem struct {
		Name    string           `json:"name" yaml:"name"`
		Display *common.Display  `json:"display,omitempty" yaml:"display,omitempty"`
		Layouts []map[string]any `json:"layouts" yaml:"layouts"`
	}
	type tmpTabLayoutSpec struct {
		Tabs       []tmpTabItem `json:"tabs" yaml:"tabs"`
		DefaultTab string       `json:"defaultTab,omitempty" yaml:"defaultTab,omitempty"`
	}
	var tmp tmpTabLayoutSpec
	if err := staticUnmarshal(raw, &tmp); err != nil {
		return nil, err
	}
	if len(tmp.Tabs) == 0 {
		return nil, fmt.Errorf("layout.spec.tabs cannot be empty")
	}
	spec := &TabLayoutSpec{
		Tabs:       make([]TabItem, 0, len(tmp.Tabs)),
		DefaultTab: tmp.DefaultTab,
	}
	tabIndexByName := make(map[string]int, len(tmp.Tabs))
	for i, tmpTab := range tmp.Tabs {
		path := fmt.Sprintf("layout.spec.tabs[%d]", i)
		if err := common.ValidateID(tmpTab.Name); err != nil {
			return nil, fmt.Errorf("%s.name: %w", path, err)
		}
		if j, ok := tabIndexByName[tmpTab.Name]; ok {
			return nil, fmt.Errorf("%s.name %q is already used by layout.spec.tabs[%d]", path, tmpTab.Name, j)
		}
		tabIndexByName[tmpTab.Name] = i
		tab := TabItem{
			Name:    tmpTab.Name,
			Display: tmpTab.Display,
			Layouts: make([]GridLayout, 0, len(tmpTab.Layouts)),
		}
		for j, rawLayout := range tmpTab.Layouts {
			layoutPath := fmt.Sprintf("%s.layouts[%d]", path, j)
			data, err := staticMarshal(rawLayout)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", layoutPath, err)
			}
			var layout GridLayout
			if err := staticUnmarshal(data, &layout); err != nil {
				return nil, fmt.Errorf("%s: %w", layoutPath, err)
			}
			tab.Layouts = append(tab.Layouts, layout)
		}
		spec.Tabs = append(spec.Tabs, tab)
	}
	if _, ok := tabIndexByName[tmp.DefaultTab]; len(tmp.DefaultTab) > 0 && !ok {
		return nil, fmt.Errorf("layout.spec.defaultTab %q does not match the name of any tab", tmp.DefaultTab)
	}
	return spec, nil
}

// validateGridItems rejects items without content: a missing or null "content" leaves a nil pointer
// that the JSONRef unmarshaller never sees, so it has to be checked by the owner of the items.
func validateGridItems(items []GridItem, path string) error {
	for i, item := range items {
		if item.Content == nil {
			return fmt.Errorf("%s[%d].content cannot be empty", path, i)
		}
	}
	return nil
}
