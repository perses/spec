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

package dev.perses.spec.dashboard;

import com.fasterxml.jackson.annotation.JsonInclude;
import com.fasterxml.jackson.databind.JsonMappingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.exc.InvalidFormatException;
import dev.perses.spec.dashboard.panel.Link;
import org.junit.jupiter.api.Test;

import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.Map;

import static org.junit.jupiter.api.Assertions.*;

public class SpecUnmarshalTest {
    private final ObjectMapper mapper = new ObjectMapper();

    private String readResource(String resourcePath) throws Exception {
        try (InputStream is = getClass().getResourceAsStream(resourcePath)) {
            assertNotNull(is, "resource not found: " + resourcePath);
            return new String(is.readAllBytes(), StandardCharsets.UTF_8);
        }
    }

    @Test
    public void testUnmarshalTabsLayout() throws Exception {
        String json = readResource("/dev/perses/spec/dashboard/simple_tabs_dashboard.json");

        Spec d = mapper.readValue(json, Spec.class);
        assertNotNull(d);
        assertEquals("Tabs Dashboard", d.display.name);
        assertEquals(1, d.layouts.size());

        Layout layout = d.layouts.get(0);
        assertEquals(Layout.LayoutKind.Tabs, layout.kind);
        assertNotNull(layout.spec);

        Layout.TabLayoutSpec tabsSpec = mapper.convertValue(layout.spec, Layout.TabLayoutSpec.class);
        assertEquals("overview", tabsSpec.defaultTab);
        assertEquals(2, tabsSpec.tabs.size());

        Layout.TabItem overview = tabsSpec.tabs.get(0);
        assertEquals("overview", overview.name);
        assertEquals("Overview", overview.display.name);
        assertEquals(1, overview.layouts.size());
        assertEquals(Layout.LayoutKind.Grid, overview.layouts.get(0).getKind());
        Layout.GridLayoutSpec cpuGroup = overview.layouts.get(0).spec;
        assertEquals("CPU", cpuGroup.display.title);
        assertEquals("#/spec/panels/cpu", cpuGroup.items.get(0).content.ref);

        Layout.TabItem details = tabsSpec.tabs.get(1);
        assertEquals("details", details.name);
        assertNull(details.display);
        assertTrue(details.layouts.isEmpty());

        // Null fields are absent from the input, so they are skipped.
        ObjectMapper nonNullMapper = mapper.copy().setDefaultPropertyInclusion(JsonInclude.Include.NON_NULL);
        assertEquals(mapper.readTree(json).at("/layouts/0/spec"), nonNullMapper.valueToTree(tabsSpec));
    }

    @Test
    public void testGridLayoutKindIsAlwaysGrid() throws Exception {
        Layout.GridLayoutSpec spec = new Layout.GridLayoutSpec();
        spec.items = List.of();
        assertEquals(mapper.readTree("{\"kind\": \"Grid\", \"spec\": {\"items\": []}}"),
                mapper.copy().setDefaultPropertyInclusion(JsonInclude.Include.NON_NULL)
                        .valueToTree(new Layout.GridLayout(spec)));

        String nestedTabs = """
                {
                  "tabs": [
                    {"name": "outer", "layouts": [{"kind": "Tabs", "spec": {"tabs": []}}]}
                  ]
                }
                """;
        JsonMappingException e = assertThrows(JsonMappingException.class,
                () -> mapper.readValue(nestedTabs, Layout.TabLayoutSpec.class));
        assertTrue(e.getMessage().contains("layout.kind must be \"Grid\", got \"Tabs\""), e.getMessage());
    }

    @Test
    public void testTabLayoutSpecDefaults() throws Exception {
        Layout.TabItem tab = new Layout.TabItem();
        tab.name = "overview";
        Layout.TabLayoutSpec spec = new Layout.TabLayoutSpec();
        spec.tabs = List.of(tab);
        assertEquals(mapper.readTree("{\"tabs\": [{\"name\": \"overview\", \"layouts\": []}]}"), mapper.valueToTree(spec));

        Layout.TabLayoutSpec decoded = mapper.readValue("{\"tabs\": [{\"name\": \"overview\", \"layouts\": []}]}",
                Layout.TabLayoutSpec.class);
        assertNull(decoded.defaultTab);
    }

    @Test
    public void testUnmarshalRepeatVariable() throws Exception {
        String json = readResource("/dev/perses/spec/dashboard/repeat_variable_dashboard.json");

        Spec d = mapper.readValue(json, Spec.class);
        assertNotNull(d);
        assertEquals("Repeat Variable Dashboard", d.display.name);
        assertEquals(1, d.layouts.size());

        Layout layout = d.layouts.getFirst();
        assertEquals(Layout.LayoutKind.Grid, layout.kind);

        @SuppressWarnings("unchecked")
        Map<String, Object> spec = (Map<String, Object>) layout.spec;
        assertNotNull(spec);

        @SuppressWarnings("unchecked")
        List<Map<String, Object>> items =
                (List<Map<String, Object>>) spec.get("items");
        assertEquals(1, items.size());

        @SuppressWarnings("unchecked")
        Map<String, Object> rv = (Map<String, Object>) items.getFirst().get("repeatVariable");
        assertNotNull(rv);
        assertEquals("env", rv.get("value"));
        assertEquals(3, rv.get("maxPer"));
        assertEquals("horizontal", rv.get("alignment"));
    }

    @Test
    public void testUnmarshalRepeatVariableInvalidAlignmentIsRejected() {
        String json = """
                {
                  "value": "env",
                  "alignment": "diagonal"
                }
                """;

        assertThrows(InvalidFormatException.class,
                () -> mapper.readValue(json, Layout.RepeatVariable.class),
                "Expected InvalidFormatException for unknown alignment value");
    }

    @Test
    public void testUnmarshalFullDashboard() throws Exception {
        String json = readResource("/dev/perses/spec/dashboard/simple_spec_dashboard.json");

        Spec d = mapper.readValue(json, Spec.class);
        assertNotNull(d);
        assertNotNull(d.display);
        assertEquals("My Dashboard", d.display.name);
        assertEquals("A test dashboard", d.display.description);
        assertNotNull(d.datasources);
        assertTrue(d.datasources.containsKey("prom"));
        assertNotNull(d.variables);
        assertEquals(0, d.variables.size());
    }

    @Test
    public void testUnmarshalTagLinkAndEmptyURL() throws Exception {
        String json = """
                {
                  "panels": {},
                  "layouts": [],
                  "duration": null,
                  "links": [
                    {"name": "Traffic", "tags": ["traffic"], "keepTime": true, "includeVariables": true, "targetBlank": true},
                    {"name": "todo", "url": ""}
                  ]
                }
                """;

        Spec dashboard = mapper.readValue(json, Spec.class);
        assertEquals(2, dashboard.Links.size());

        Link tagLink = dashboard.Links.get(0);
        assertEquals("Traffic", tagLink.name);
        assertEquals(List.of("traffic"), tagLink.tags);
        assertEquals(Boolean.TRUE, tagLink.keepTime);
        assertEquals(Boolean.TRUE, tagLink.includeVariables);
        assertEquals(Boolean.TRUE, tagLink.targetBlank);
        assertNull(tagLink.url);

        Link urlLink = dashboard.Links.get(1);
        assertEquals("todo", urlLink.name);
        assertEquals("", urlLink.url);
        assertNull(urlLink.tags);
        assertNull(urlLink.placement);
    }

    @Test
    public void testUnmarshalLinkPlacement() throws Exception {
        String header = """
                {
                  "panels": {},
                  "layouts": [],
                  "duration": "1h",
                  "links": [
                    {"name": "Docs", "url": "https://perses.dev", "placement": "header"}
                  ]
                }
                """;
        Spec dashboard = mapper.readValue(header, Spec.class);
        assertEquals(Link.LinkPlacement.HEADER, dashboard.Links.get(0).placement);

        Link data = mapper.readValue("""
                {"url": "https://perses.dev", "placement": "data"}
                """, Link.class);
        assertEquals(Link.LinkPlacement.DATA, data.placement);

        assertThrows(InvalidFormatException.class, () -> mapper.readValue("""
                {"url": "https://perses.dev", "placement": ""}
                """, Link.class));
        assertThrows(InvalidFormatException.class, () -> mapper.readValue("""
                {
                  "panels": {},
                  "layouts": [],
                  "duration": "1h",
                  "links": [{"url": "https://perses.dev", "placement": "panel"}]
                }
                """, Spec.class));
    }
}
