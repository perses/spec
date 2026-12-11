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

import type { BaseMetadata } from './base-metadata';

/**
 * The topology returned by a graph query: nodes, and the edges between them.
 *
 * This is the logical and informational content of a graph only.
 * Rendering decisions (positions, sizes, colors, layout) are made by the panel.
 */
export type GraphData = {
  nodes: GraphDataNode[];
  edges: GraphDataEdge[];
  metadata?: GraphMetadata;
};

export interface GraphMetadata extends BaseMetadata {
  [key: string]: unknown;
}

/** Severity of an item (node or edge), as reported by the data rather than derived from a threshold. */
export type GraphStatus = 'ok' | 'info' | 'warning' | 'error';

/** A small caption drawn beside an item's label, e.g. a count or a severity tally. */
export interface GraphBadge {
  text: string;
  status?: GraphStatus;
}

/** One entry of an item's context menu. */
export interface GraphMenuItem {
  label: string;
  badges?: GraphBadge[];
  /** Link opened when the entry is clicked. */
  url?: string;
  /** Source-specific data handed to the host's link resolver; never rendered. */
  attributes?: Record<string, unknown>;
}

/** An item's context menu: an optional header above its entries. */
export interface GraphMenu {
  title?: string;
  items: GraphMenuItem[];
}

export interface GraphDataNode {
  /** Unique within the graph; edges refer to nodes by this id. */
  id: string;
  label?: string;
  /** Name of an icon known to the rendering panel. A node without an icon is drawn as a plain labelled box. */
  icon?: string;
  /** Link opened when the node is clicked, unless the host's link resolver provides one. */
  url?: string;
  status?: GraphStatus;
  badges?: GraphBadge[];
  /** Plain text. */
  tooltip?: string;
  menu?: GraphMenu;
  /** Source-specific data handed to the host's link resolver; never rendered. */
  attributes?: Record<string, unknown>;
}

export interface GraphDataEdge {
  /** Needed only to tell apart several edges joining the same pair of nodes. */
  id?: string;
  /** The `id` of a node. */
  source: string;
  /** The `id` of a node. */
  target: string;
  label?: string;
  /** Plain text. */
  tooltip?: string;
  /** Source-specific data handed to the host's link resolver; never rendered. */
  attributes?: Record<string, unknown>;
}
