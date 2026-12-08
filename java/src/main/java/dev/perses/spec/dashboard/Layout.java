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
import com.fasterxml.jackson.annotation.JsonProperty;
import com.fasterxml.jackson.annotation.JsonPropertyOrder;
import dev.perses.spec.common.Display;
import dev.perses.spec.common.JSONRef;

import java.util.List;

@JsonInclude(JsonInclude.Include.NON_NULL)
public class Layout {
    public enum LayoutKind {Grid, Tabs}

    @JsonProperty(value = "kind", required = true)
    public LayoutKind kind;

    @JsonProperty("spec")
    public Object spec; // GridLayoutSpec when kind == Grid, TabLayoutSpec when kind == Tabs

    public enum RepeatVariableAlignment {
        @JsonProperty("horizontal")
        horizontal,
        @JsonProperty("vertical")
        vertical
    }

    public static class RepeatVariable {
        @JsonProperty(value = "value", required = true)
        public String value;
        @JsonProperty("maxPer")
        public Integer maxPer;
        @JsonProperty("alignment")
        public RepeatVariableAlignment alignment;
    }

    public static class GridItem {
        @JsonProperty("x")
        public int x;
        @JsonProperty("y")
        public int y;
        @JsonProperty("width")
        public int width;
        @JsonProperty("height")
        public int height;
        @JsonProperty(value = "content", required = true)
        public JSONRef content;
        @JsonProperty("repeatVariable")
        public RepeatVariable repeatVariable;
    }

    public static class GridLayoutCollapse {
        @JsonProperty("open")
        public boolean open;
    }

    public enum VisibilityOperator {
        @JsonProperty("equals")
        EQUALS,
        @JsonProperty("notEquals")
        NOT_EQUALS,
        @JsonProperty("matches")
        MATCHES,
        @JsonProperty("notMatches")
        NOT_MATCHES
    }

    @JsonInclude(JsonInclude.Include.NON_NULL)
    public static class Visibility {
        @JsonProperty(value = "variable", required = true)
        public String variable;
        @JsonProperty("operator")
        public VisibilityOperator operator;
        @JsonProperty(value = "value", required = true)
        public List<String> value;
    }

    public static class GridLayoutDisplay {
        @JsonProperty("title")
        public String title;
        @JsonProperty("collapse")
        public GridLayoutCollapse collapse;
        @JsonProperty("visibility")
        public Visibility visibility;
    }

    public static class GridLayoutSpec {
        @JsonProperty("display")
        public GridLayoutDisplay display;
        @JsonProperty(value = "items", required = true)
        public List<GridItem> items;
        @JsonProperty("repeatVariable")
        public String repeatVariable;
    }

    /**
     * A layout that can only be of kind Grid, used where no other kind of layout is allowed, such as inside a tab.
     * It has the same JSON representation as a Layout of kind Grid. The kind is always serialized as Grid, and
     * deserializing any other kind fails.
     */
    @JsonInclude(JsonInclude.Include.NON_NULL)
    @JsonPropertyOrder({"kind", "spec"})
    public static class GridLayout {
        @JsonProperty(value = "spec", required = true)
        public GridLayoutSpec spec;

        public GridLayout() {
        }

        public GridLayout(GridLayoutSpec spec) {
            this.spec = spec;
        }

        @JsonProperty(value = "kind", required = true)
        public LayoutKind getKind() {
            return LayoutKind.Grid;
        }

        @JsonProperty("kind")
        public void setKind(LayoutKind kind) {
            if (kind != LayoutKind.Grid) {
                throw new IllegalArgumentException("layout.kind must be \"Grid\", got \"" + kind + "\"");
            }
        }
    }

    /**
     * A tab of a Tabs layout, holding the panel groups (Grid layouts) displayed when the tab is selected.
     */
    @JsonInclude(JsonInclude.Include.NON_NULL)
    public static class TabItem {
        /** Stable identifier of the tab (used in URLs), unique within the Tabs layout. */
        @JsonProperty(value = "name", required = true)
        public String name;
        /** Label (and optional description) shown in the tab bar. The name is used when not set. */
        @JsonProperty("display")
        public Display display;
        /** The panel groups of this tab. Required, but can be empty. Only Grid layouts are allowed. */
        @JsonProperty(value = "layouts", required = true)
        public List<GridLayout> layouts;
    }

    /**
     * Organizes the panel groups of a dashboard into tabs. A Tabs layout must be the only layout of a dashboard.
     */
    @JsonInclude(JsonInclude.Include.NON_NULL)
    public static class TabLayoutSpec {
        @JsonProperty(value = "tabs", required = true)
        public List<TabItem> tabs;
        /**
         * Name of the tab to show by default. Defaults to the first tab.
         */
        @JsonProperty("defaultTab")
        public String defaultTab;
    }

    public Layout() {
    }
}
