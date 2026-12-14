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

import { describe, expect, it } from 'vitest';

import { linkSchema, tagSchema } from './panel';

describe('linkSchema', () => {
  it.each([
    {
      name: 'url',
      input: {
        name: ' Docs ',
        url: ' https://perses.dev ',
        tooltip: 'docs',
        renderVariables: true,
        targetBlank: true,
        keepTime: true,
        includeVariables: true,
      },
      output: {
        name: 'Docs',
        url: 'https://perses.dev',
        tooltip: 'docs',
        renderVariables: true,
        targetBlank: true,
        keepTime: true,
        includeVariables: true,
      },
    },
    {
      name: 'tags',
      input: {
        name: ' Service detail ',
        url: '   ',
        tags: [' traffic ', 'billing'],
        keepTime: true,
        includeVariables: true,
      },
      output: { name: 'Service detail', tags: ['traffic', 'billing'], keepTime: true, includeVariables: true },
    },
    {
      name: 'nel-padded tag',
      input: { name: 'Traffic', tags: ['\u0085traffic\u0085'] },
      output: { name: 'Traffic', tags: ['traffic'] },
    },
    {
      name: 'bom tag',
      input: { name: 'Traffic', tags: ['\ufefftraffic'] },
      output: { name: 'Traffic', tags: ['\ufefftraffic'] },
    },
    {
      name: 'trimmed tag length',
      input: { name: 'Traffic', tags: [` ${'a'.repeat(50)} `] },
      output: { name: 'Traffic', tags: ['a'.repeat(50)] },
    },
  ])('normalizes a $name link', ({ input, output }) => {
    const parsed = linkSchema.parse(input);
    expect(parsed).toEqual(output);
    if ('tags' in output) {
      expect(parsed).not.toHaveProperty('url');
      return;
    }
    expect(parsed).not.toHaveProperty('tags');
    expect(parsed).toHaveProperty('url');
  });

  it.each([
    { name: 'neither', input: { name: 'Docs' }, output: { name: 'Docs', url: '' } },
    { name: 'blank url', input: { name: 'todo', url: '' }, output: { name: 'todo', url: '' } },
    { name: 'whitespace url', input: { url: '   ' }, output: { url: '' } },
    { name: 'null tags', input: { url: 'https://perses.dev', tags: null }, output: { url: 'https://perses.dev' } },
  ])('keeps a $name placeholder', ({ input, output }) => {
    const parsed = linkSchema.parse(input);
    expect(parsed).toEqual(output);
    expect(parsed).not.toHaveProperty('tags');
    expect(Object.values(parsed).every((value) => value !== undefined)).toBe(true);
  });

  it('keeps an explicit placement and omits it when absent', () => {
    expect(linkSchema.parse({ url: 'https://perses.dev', placement: 'data' })).toEqual({
      url: 'https://perses.dev',
      placement: 'data',
    });
    expect(linkSchema.parse({ name: 'Traffic', tags: ['traffic'], placement: 'header' })).toEqual({
      name: 'Traffic',
      tags: ['traffic'],
      placement: 'header',
    });
    expect(linkSchema.parse({ url: 'https://perses.dev' })).not.toHaveProperty('placement');
  });

  it('omits undefined keys', () => {
    expect(Object.keys(linkSchema.parse({ url: 'https://perses.dev' }))).toEqual(['url']);
    expect(Object.keys(linkSchema.parse({ name: 'Traffic', tags: ['traffic'], targetBlank: true })).sort()).toEqual([
      'name',
      'tags',
      'targetBlank',
    ]);
  });

  it.each([
    [{ name: 'Docs', url: ' https://perses.dev ', tags: ['traffic'] }, 'link must set either a url or tags, not both'],
    [{ name: 'Docs', tags: ['traffic', ' '] }, 'link tag must not be empty'],
    [{ name: '  ', tags: ['traffic'] }, 'a tag link must set a name'],
    [{ name: 'Traffic', tags: ['traffic'], renderVariables: true }, 'renderVariables is only valid on a URL link'],
    [
      { name: 'Traffic', tags: Array.from({ length: 21 }, (_, i) => String(i + 1)) },
      'cannot contain more than 20 tags',
    ],
    [{ name: 'Traffic', tags: ['a'.repeat(51)] }, 'cannot contain more than 50 characters'],
    [{ name: 'Traffic', tags: ['é'.repeat(51)] }, 'cannot contain more than 50 characters'],
    [{ name: 'Traffic', tags: ['\u0085'] }, 'link tag must not be empty'],
    [{ url: 'https://perses.dev', placement: 'panel' }, 'Invalid option'],
    [{ url: 'https://perses.dev', placement: '' }, 'Invalid option'],
  ])('rejects %j', (input, message) => {
    expect(() => linkSchema.parse(input)).toThrow(message);
  });
});

describe('tagSchema', () => {
  it('returns the original strings', () => {
    expect(tagSchema.parse(['  ops '])).toEqual(['  ops ']);
  });

  it('accepts an empty list and a tag at the ceilings', () => {
    expect(tagSchema.parse([])).toEqual([]);
    expect(tagSchema.safeParse(Array.from({ length: 20 }, (_, index) => String(index + 1))).success).toBe(true);
    expect(tagSchema.safeParse(['a'.repeat(50)]).success).toBe(true);
    expect(tagSchema.safeParse([` ${'a'.repeat(50)} `]).success).toBe(true);
  });

  it.each([
    [[''], 'link tag must not be empty'],
    [['\u0085'], 'link tag must not be empty'],
    [['a'.repeat(51)], `tag ${JSON.stringify('a'.repeat(51))} cannot contain more than 50 characters`],
    [['é'.repeat(51)], `tag ${JSON.stringify('é'.repeat(51))} cannot contain more than 50 characters`],
    [Array.from({ length: 21 }, (_, index) => String(index + 1)), 'cannot contain more than 20 tags'],
  ])('rejects %j', (input, message) => {
    const parsed = tagSchema.safeParse(input);
    expect(parsed.success).toBe(false);
    expect(!parsed.success && parsed.error.issues[0]?.message).toBe(message);

    const fromLink = linkSchema.safeParse({ name: 'link', tags: input });
    expect(fromLink.success).toBe(false);
    expect(!fromLink.success && fromLink.error.issues[0]?.message).toBe(message);
  });
});
