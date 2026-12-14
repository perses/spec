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

import { z } from 'zod';

import type { Link, PanelDefinition, PanelDisplay, PanelSpec, QueryDefinition } from '../dashboard';
import { annotationSpecSchema } from './annotation';
import { pluginSchema } from './plugin';
import type { PluginSchema } from './plugin';

export const panelDisplaySpec: z.ZodType<PanelDisplay, PanelDisplay> = z.object({
  name: z.string().optional(),
  description: z.string().optional(),
});

export const querySpecSchema: z.ZodType<QueryDefinition, QueryDefinition> = z.object({
  kind: z.string().min(1),
  spec: z.object({
    name: z.string().optional(),
    plugin: pluginSchema,
  }),
});

// Same ceilings as perses Metadata.validateTags. [...tag] counts Unicode code points, like utf8.RuneCountInString.
const maxTags = 20;
const maxTagRunes = 50;

// Tag list constraints. An empty list is valid.
// Checks use trimGo. parse returns the original strings, including surrounding spaces.
export const tagSchema: z.ZodType<string[], string[]> = z.array(z.string()).superRefine((raw, ctx) => {
  const tags = trimTags(raw);
  if (raw.length > 0 && tags.length !== raw.length) {
    ctx.addIssue({ code: 'custom', message: 'link tag must not be empty' });
  }
  for (const tag of tags) {
    if ([...tag].length > maxTagRunes) {
      ctx.addIssue({
        code: 'custom',
        message: `tag ${JSON.stringify(tag)} cannot contain more than ${maxTagRunes} characters`,
      });
    }
  }
  if (tags.length > maxTags) {
    ctx.addIssue({ code: 'custom', message: `cannot contain more than ${maxTags} tags` });
  }
});

const linkInputSchema = z.object({
  name: z.string().optional(),
  url: z.string().optional(),
  tooltip: z.string().optional(),
  renderVariables: z.boolean().optional(),
  targetBlank: z.boolean().optional(),
  tags: z.array(z.string()).nullish(),
  keepTime: z.boolean().optional(),
  includeVariables: z.boolean().optional(),
  placement: z.enum(['header', 'data']).optional(),
});

export const linkSchema: z.ZodType<Link, z.input<typeof linkInputSchema>> = linkInputSchema
  .superRefine((link, ctx) => {
    const url = trimGo(link.url ?? '');
    const name = trimGo(link.name ?? '');
    const rawTags = link.tags ?? [];
    const parsedTags = tagSchema.safeParse(rawTags);
    if (!parsedTags.success) {
      for (const issue of parsedTags.error.issues) {
        ctx.addIssue({ code: 'custom', message: issue.message });
      }
    }
    const tags = trimTags(rawTags);
    if (url.length > 0 && tags.length > 0) {
      ctx.addIssue({ code: 'custom', message: 'link must set either a url or tags, not both' });
    }
    if (tags.length > 0 && link.renderVariables === true) {
      ctx.addIssue({ code: 'custom', message: 'renderVariables is only valid on a URL link' });
    }
    if (tags.length > 0 && name.length === 0) {
      ctx.addIssue({ code: 'custom', message: 'a tag link must set a name' });
    }
  })
  .transform((link): Link => {
    const url = trimGo(link.url ?? '');
    const name = trimGo(link.name ?? '') || undefined;
    const tags = trimTags(link.tags ?? []);
    const shared = definedFields({
      tooltip: link.tooltip,
      keepTime: link.keepTime,
      includeVariables: link.includeVariables,
      targetBlank: link.targetBlank,
      placement: link.placement,
    });
    if (tags.length > 0) {
      return { ...shared, name: name ?? '', tags };
    }
    return { ...shared, ...definedFields({ name, renderVariables: link.renderVariables }), url };
  });

function trimGo(value: string): string {
  return value.replace(/^[\t\n\v\f\r\u0085\p{Z}]+|[\t\n\v\f\r\u0085\p{Z}]+$/gu, '');
}

function trimTags(tags: readonly string[]): string[] {
  return tags.map(trimGo).filter((tag) => tag.length > 0);
}

function definedFields<T extends Record<string, unknown>>(fields: T): { [K in keyof T]?: T[K] } {
  return Object.fromEntries(Object.entries(fields).filter(([, value]) => value !== undefined)) as {
    [K in keyof T]?: T[K];
  };
}

// Input stays the loose JSON object. Output is the URLLink | TagLink union.
export const panelSpecSchema: z.ZodType<PanelSpec> = z.object({
  display: panelDisplaySpec.optional(),
  plugin: pluginSchema,
  queries: z.array(querySpecSchema).optional(),
  links: z.array(linkSchema).optional(),
  annotations: z.array(annotationSpecSchema).optional(),
});

export function buildPanelSpecSchema(customPluginSchema: PluginSchema): z.ZodType<PanelSpec> {
  return z.object({
    display: panelDisplaySpec.optional(),
    plugin: customPluginSchema,
    queries: z.array(querySpecSchema).optional(),
    links: z.array(linkSchema).optional(),
    annotations: z.array(annotationSpecSchema).optional(),
  });
}

export const panelDefinitionSchema: z.ZodType<PanelDefinition> = z.object({
  kind: z.literal('Panel'),
  spec: panelSpecSchema,
});

export function buildPanelDefinitionSchema(customPluginSchema: PluginSchema): z.ZodType<PanelDefinition> {
  return z.object({
    kind: z.literal('Panel'),
    spec: buildPanelSpecSchema(customPluginSchema),
  });
}
