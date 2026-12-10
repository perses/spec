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
	"errors"
	"fmt"
	"reflect"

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

// GridLayout is a Layout restricted to kind Grid, used inside a tab. Kind is always marshalled as "Grid".
type GridLayout struct {
	Kind LayoutKind     `json:"kind" yaml:"kind"`
	Spec GridLayoutSpec `json:"spec" yaml:"spec"`
}

func (g GridLayout) MarshalJSON() ([]byte, error) {
	type plain GridLayout
	g.Kind = KindGridLayout
	return json.Marshal(plain(g))
}

func (g GridLayout) MarshalYAML() (any, error) {
	type plain GridLayout
	g.Kind = KindGridLayout
	return plain(g), nil
}

func (g *GridLayout) UnmarshalJSON(data []byte) error {
	type gridLayout GridLayout
	var tmp gridLayout
	if err := json.Unmarshal(data, &tmp); err != nil {
		return renameTypeError(err, reflect.TypeFor[gridLayout](), reflect.TypeFor[GridLayout]())
	}
	return g.set(GridLayout(tmp))
}

func (g *GridLayout) UnmarshalYAML(unmarshal func(any) error) error {
	type gridLayout GridLayout
	var tmp gridLayout
	if err := unmarshal(&tmp); err != nil {
		return err
	}
	return g.set(GridLayout(tmp))
}

func (g *GridLayout) set(tmp GridLayout) error {
	if err := tmp.validate("layout"); err != nil {
		return err
	}
	*g = tmp
	return nil
}

func (g *GridLayout) validate(path string) error {
	if g.Kind != KindGridLayout {
		return fmt.Errorf("%s.kind must be %q, got %q", path, KindGridLayout, g.Kind)
	}
	return validateGridItems(g.Spec.Items, path+".spec.items")
}

type TabItem struct {
	Name    string          `json:"name" yaml:"name"`
	Display *common.Display `json:"display,omitempty" yaml:"display,omitempty"`
	// Required, but can be empty. A nil slice is marshalled as [].
	Layouts []GridLayout `json:"layouts" yaml:"layouts"`
}

func (t TabItem) MarshalJSON() ([]byte, error) {
	type plain TabItem
	if t.Layouts == nil {
		t.Layouts = []GridLayout{}
	}
	return json.Marshal(plain(t))
}

func (t TabItem) MarshalYAML() (any, error) {
	type plain TabItem
	if t.Layouts == nil {
		t.Layouts = []GridLayout{}
	}
	return plain(t), nil
}

type TabLayoutSpec struct {
	Tabs []TabItem `json:"tabs" yaml:"tabs"`
	// Name of the tab shown by default. When nil, the first tab is shown.
	DefaultTab *string `json:"defaultTab,omitempty" yaml:"defaultTab,omitempty"`
}

func (t *TabLayoutSpec) UnmarshalJSON(data []byte) error {
	return t.unmarshal(func(v any) error {
		return json.Unmarshal(data, v)
	})
}

func (t *TabLayoutSpec) UnmarshalYAML(unmarshal func(any) error) error {
	return t.unmarshal(unmarshal)
}

func (t *TabLayoutSpec) unmarshal(unmarshal func(any) error) error {
	// Layouts are first decoded without GridLayout's own validation, so errors report their full path.
	type rawGridLayout GridLayout
	var rawLayouts struct {
		Tabs []struct {
			Layouts []rawGridLayout `json:"layouts" yaml:"layouts"`
		} `json:"tabs" yaml:"tabs"`
	}
	// On a decoding error, the decode below fails too, with a clearer error.
	if err := unmarshal(&rawLayouts); err == nil {
		for i, tab := range rawLayouts.Tabs {
			for j := range tab.Layouts {
				layout := GridLayout(tab.Layouts[j])
				if err := layout.validate(fmt.Sprintf("layout.spec.tabs[%d].layouts[%d]", i, j)); err != nil {
					return err
				}
			}
		}
	}
	type tabLayoutSpec TabLayoutSpec
	var tmp tabLayoutSpec
	if err := unmarshal(&tmp); err != nil {
		return renameTypeError(err, reflect.TypeFor[tabLayoutSpec](), reflect.TypeFor[TabLayoutSpec]())
	}
	spec := TabLayoutSpec(tmp)
	if err := spec.validate(); err != nil {
		return err
	}
	*t = spec
	return nil
}

func (t *TabLayoutSpec) validate() error {
	if len(t.Tabs) == 0 {
		return fmt.Errorf("layout.spec.tabs cannot be empty")
	}
	tabIndexByName := make(map[string]int, len(t.Tabs))
	for i, tab := range t.Tabs {
		path := fmt.Sprintf("layout.spec.tabs[%d]", i)
		if err := common.ValidateID(tab.Name); err != nil {
			return fmt.Errorf("%s.name: %w", path, err)
		}
		if j, ok := tabIndexByName[tab.Name]; ok {
			return fmt.Errorf("%s.name %q is already used by layout.spec.tabs[%d]", path, tab.Name, j)
		}
		tabIndexByName[tab.Name] = i
		if tab.Layouts == nil {
			return fmt.Errorf("%s.layouts is required, use an empty list for a tab without panel groups", path)
		}
		for j := range tab.Layouts {
			if err := tab.Layouts[j].validate(fmt.Sprintf("%s.layouts[%d]", path, j)); err != nil {
				return err
			}
		}
	}
	if t.DefaultTab != nil {
		if len(*t.DefaultTab) == 0 {
			return fmt.Errorf("layout.spec.defaultTab cannot be empty, omit it to show the first tab")
		}
		if _, ok := tabIndexByName[*t.DefaultTab]; !ok {
			return fmt.Errorf("layout.spec.defaultTab %q does not match the name of any tab", *t.DefaultTab)
		}
	}
	return nil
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
		spec := &TabLayoutSpec{}
		if err := staticUnmarshal(rawParameter, spec); err != nil {
			return err
		}
		d.Spec = spec
	}
	return nil
}

// renameTypeError replaces an internal decoding type by its public type in a JSON type error.
// The internal type name must be unique in the package.
func renameTypeError(err error, internal, public reflect.Type) error {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		if typeErr.Struct == internal.Name() {
			typeErr.Struct = public.Name()
		}
		if typeErr.Type == internal {
			typeErr.Type = public
		}
	}
	return err
}

// validateGridItems rejects items without content: a missing or null "content" leaves a nil pointer
// that the JSONRef unmarshaller never sees, so it has to be checked by the owner of the items.
// It also rejects items with a non-positive size or a negative position. The number of columns of the grid is left
// to the implementation, so the horizontal extent of an item is not bounded here.
func validateGridItems(items []GridItem, path string) error {
	for i, item := range items {
		if item.Content == nil {
			return fmt.Errorf("%s[%d].content cannot be empty", path, i)
		}
		if item.Width < 1 {
			return fmt.Errorf("%s[%d].width must be strictly positive, got %d", path, i, item.Width)
		}
		if item.Height < 1 {
			return fmt.Errorf("%s[%d].height must be strictly positive, got %d", path, i, item.Height)
		}
		if item.X < 0 {
			return fmt.Errorf("%s[%d].x cannot be negative, got %d", path, i, item.X)
		}
		if item.Y < 0 {
			return fmt.Errorf("%s[%d].y cannot be negative, got %d", path, i, item.Y)
		}
	}
	return nil
}
