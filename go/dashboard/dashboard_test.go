package dashboard

import (
	"encoding/json"
	"testing"

	"github.com/perses/spec/go/datasource"
	"github.com/perses/spec/go/plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestUnmarshalSpec(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		yaml    string
		want    Spec
		wantErr string
	}{
		{
			name: "panel and datasource",
			json: `{"datasources":{"prom":{"default":true,"plugin":{"kind":"PrometheusDatasource","spec":{}}}},"panels":{"cpu":{"kind":"Panel","spec":{"plugin":{"kind":"TimeSeriesChart","spec":{}}}}}}`,
			yaml: "{datasources: {prom: {default: true, plugin: {kind: PrometheusDatasource, spec: {}}}}, panels: {cpu: {kind: Panel, spec: {plugin: {kind: TimeSeriesChart, spec: {}}}}}}",
			want: Spec{
				Datasources: map[string]*datasource.Spec{
					"prom": {Default: true, Plugin: plugin.Plugin{Kind: "PrometheusDatasource", Spec: map[string]any{}}},
				},
				Panels: map[string]*Panel{
					"cpu": {Kind: "Panel", Spec: PanelSpec{Plugin: plugin.Plugin{Kind: "TimeSeriesChart", Spec: map[string]any{}}}},
				},
				Duration: "1h",
			},
		},
		{
			name: "no panel",
			json: `{"panels":{}}`,
			yaml: "{panels: {}}",
			want: Spec{Panels: map[string]*Panel{}, Duration: "1h"},
		},
		{
			name:    "null panel",
			json:    `{"panels":{"cpu":null}}`,
			yaml:    "{panels: {cpu: null}}",
			wantErr: `panel "cpu" must not be null`,
		},
		{
			name:    "null datasource",
			json:    `{"datasources":{"prom":null},"panels":{}}`,
			yaml:    "datasources:\n  prom:\npanels: {}\n",
			wantErr: `datasource "prom" must not be null`,
		},
		{
			name: "dashboard link header",
			json: `{"panels":{},"layouts":[],"duration":"1h","links":[{"name":"Docs","url":"https://perses.dev"},{"name":"Docs","url":"https://perses.dev","placement":"header"}]}`,
			yaml: "{panels: {}, layouts: [], duration: 1h, links: [{name: Docs, url: https://perses.dev}, {name: Docs, url: https://perses.dev, placement: header}]}",
			want: Spec{
				Panels:   map[string]*Panel{},
				Layouts:  []Layout{},
				Duration: "1h",
				Links: []Link{
					{Name: "Docs", URL: "https://perses.dev"},
					{Name: "Docs", URL: "https://perses.dev", Placement: LinkPlacementHeader},
				},
			},
		},
		{
			name:    "dashboard link data placement",
			json:    `{"panels":{},"layouts":[],"duration":"1h","links":[{"url":"https://perses.dev","placement":"data"}]}`,
			yaml:    "{panels: {}, layouts: [], duration: 1h, links: [{url: https://perses.dev, placement: data}]}",
			wantErr: `dashboard links[0] placement "data" is only valid on a panel link`,
		},
		{
			name:    "layout item without content",
			json:    `{"panels":{},"layouts":[{"kind":"Grid","spec":{"items":[{"x":0,"y":0,"width":1,"height":1}]}}]}`,
			yaml:    "{panels: {}, layouts: [{kind: Grid, spec: {items: [{x: 0, y: 0, width: 1, height: 1}]}}]}",
			wantErr: "layout.spec.items[0].content cannot be empty",
		},
		{
			name: "tabs layout as the only layout",
			json: `{"panels":{},"layouts":[{"kind":"Tabs","spec":{"tabs":[{"name":"overview","layouts":[]}]}}]}`,
			yaml: "{panels: {}, layouts: [{kind: Tabs, spec: {tabs: [{name: overview, layouts: []}]}}]}",
			want: Spec{
				Panels: map[string]*Panel{},
				Layouts: []Layout{
					{Kind: KindTabLayout, Spec: &TabLayoutSpec{Tabs: []TabItem{{Name: "overview", Layouts: []GridLayout{}}}}},
				},
				Duration: "1h",
			},
		},
		{
			name: "several grid layouts",
			json: `{"panels":{},"layouts":[{"kind":"Grid","spec":{"items":[]}},{"kind":"Grid","spec":{"items":[]}}]}`,
			yaml: "{panels: {}, layouts: [{kind: Grid, spec: {items: []}}, {kind: Grid, spec: {items: []}}]}",
			want: Spec{
				Panels: map[string]*Panel{},
				Layouts: []Layout{
					{Kind: KindGridLayout, Spec: &GridLayoutSpec{Items: []GridItem{}}},
					{Kind: KindGridLayout, Spec: &GridLayoutSpec{Items: []GridItem{}}},
				},
				Duration: "1h",
			},
		},
		{
			name:    "tabs layout mixed with a grid layout",
			json:    `{"panels":{},"layouts":[{"kind":"Grid","spec":{"items":[]}},{"kind":"Tabs","spec":{"tabs":[{"name":"overview","layouts":[]}]}}]}`,
			yaml:    "{panels: {}, layouts: [{kind: Grid, spec: {items: []}}, {kind: Tabs, spec: {tabs: [{name: overview, layouts: []}]}}]}",
			wantErr: "layouts[1]: a Tabs layout must be the only layout of the dashboard",
		},
		{
			name:    "two tabs layouts",
			json:    `{"panels":{},"layouts":[{"kind":"Tabs","spec":{"tabs":[{"name":"a","layouts":[]}]}},{"kind":"Tabs","spec":{"tabs":[{"name":"b","layouts":[]}]}}]}`,
			yaml:    "{panels: {}, layouts: [{kind: Tabs, spec: {tabs: [{name: a, layouts: []}]}}, {kind: Tabs, spec: {tabs: [{name: b, layouts: []}]}}]}",
			wantErr: "layouts[0]: a Tabs layout must be the only layout of the dashboard",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, format := range []struct {
				name string
				raw  string
				call func([]byte, any) error
			}{
				{"json", tt.json, json.Unmarshal},
				{"yaml", tt.yaml, yaml.Unmarshal},
			} {
				t.Run(format.name, func(t *testing.T) {
					var spec Spec
					err := format.call([]byte(format.raw), &spec)
					if tt.wantErr != "" {
						require.EqualError(t, err, tt.wantErr)
						return
					}
					require.NoError(t, err)
					assert.Equal(t, tt.want, spec)
				})
			}
		})
	}
}

func Test_validateTimezone(t *testing.T) {
	tests := []struct {
		name     string
		timezone string
		wantErr  bool
	}{
		{
			name:     "empty string is valid",
			timezone: "",
			wantErr:  false,
		},
		{
			name:     "local is valid",
			timezone: "local",
			wantErr:  false,
		},
		{
			name:     "valid IANA timezone",
			timezone: "America/New_York",
			wantErr:  false,
		},
		{
			name:     "valid UTC",
			timezone: "UTC",
			wantErr:  false,
		},
		{
			name:     "invalid timezone string",
			timezone: "Not/A_Real_Place_At_Moon",
			wantErr:  true,
		},
		{
			name:     "garbage input",
			timezone: "12345",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTimezone(tt.timezone)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateTimezone() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
