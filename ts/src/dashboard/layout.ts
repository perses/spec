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

import type { Display } from "../common";
import type { PanelRef } from "./panel";

export type LayoutDefinition = GridDefinition | TabDefinition;

export type VisibilityOperator =
  "equals" | "notEquals" | "matches" | "notMatches";

export interface Visibility {
  variable: string;
  operator?: VisibilityOperator;
  value: string[];
}

export interface GridDefinition {
  kind: "Grid";
  spec: {
    display?: {
      title: string;
      collapse?: {
        open: boolean;
      };
      visibility?: Visibility;
    };
    items: GridItemDefinition[];
    repeatVariable?: string;
  };
}

export interface RepeatVariable {
  value: string;
  maxPer?: number;
  alignment?: "horizontal" | "vertical";
}

export interface GridItemDefinition {
  x: number;
  y: number;
  width: number;
  height: number;
  content: PanelRef;
  repeatVariable?: RepeatVariable;
}

/** A Tabs layout must be the only layout of a dashboard. */
export interface TabDefinition {
  kind: "Tabs";
  spec: {
    tabs: [TabItemDefinition, ...TabItemDefinition[]];
    /** Name of the tab shown by default. When not set, the first tab is shown. */
    defaultTab?: string;
  };
}

export interface TabItemDefinition {
  /** Unique within the Tabs layout. */
  name: string;
  /** Shown in the tab bar. `name` is used when not set. */
  display?: Display;
  /** Can be empty. */
  layouts: GridDefinition[];
}
