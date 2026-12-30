import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';

const require = createRequire(import.meta.url);
const app = require('../../web/app.js');

test('highlightText does not corrupt HTML entities', () => {
  const result = app.highlightText('A & B', 'amp');
  assert.equal(result, 'A &amp; B');
  assert.ok(!result.includes('<mark'));
});

test('highlightText matches literal ampersand after escaping', () => {
  const result = app.highlightText('A & B', '&');
  assert.equal(result, 'A <mark class="search-highlight">&amp;</mark> B');
});

test('highlightText escapes script tags and prevents XSS', () => {
  const result = app.highlightText('<script>alert(1)</script>', 'script');
  assert.ok(!result.includes('<script>'));
  assert.ok(!result.includes('</script>'));
  assert.equal(
    result,
    '&lt;<mark class="search-highlight">script</mark>&gt;alert(1)&lt;/<mark class="search-highlight">script</mark>&gt;'
  );
});

test('highlightText highlights all case-insensitive occurrences', () => {
  const result = app.highlightText('foo bar FOO', 'foo');
  assert.equal(
    result,
    '<mark class="search-highlight">foo</mark> bar <mark class="search-highlight">FOO</mark>'
  );
});

test('splitTextByQuery matches consecutive strings without lastIndex drift', () => {
  const inputs = ['foo', 'foo', 'foo', 'bar foo'];
  for (const input of inputs) {
    const parts = app.splitTextByQuery(input, 'foo');
    const matched = parts.filter((p) => p.isMatch);
    assert.equal(matched.length, 1, `expected match in "${input}"`);
    assert.equal(matched[0].text.toLowerCase(), 'foo');
  }
});

test('sanitizeHtml invokes provided DOMPurify-compatible sanitizer', () => {
  let calledWith = null;
  const mockSanitizer = {
    sanitize(html) {
      calledWith = html;
      return '<p>safe</p>';
    },
  };
  const input = '<p>safe</p><img src=x onerror="alert(1)">';
  const out = app.sanitizeHtml(input, mockSanitizer);
  assert.equal(calledWith, input);
  assert.equal(out, '<p>safe</p>');
});

test('sanitizeHtml escapes raw HTML when sanitizer is unavailable', () => {
  const out = app.sanitizeHtml('<img src=x onerror="alert(1)">', null);
  assert.ok(!out.includes('<img'));
  assert.ok(out.includes('&lt;img'));
});

test('shouldHighlightCodeBlock skips diagram languages', () => {
  assert.equal(app.shouldHighlightCodeBlock('language-go'), true);
  assert.equal(app.shouldHighlightCodeBlock('language-javascript'), true);
  assert.equal(app.shouldHighlightCodeBlock('language-mermaid'), false);
  assert.equal(app.shouldHighlightCodeBlock('language-plantuml'), false);
  assert.equal(app.shouldHighlightCodeBlock('language-puml'), false);
});

test('prepareMermaidNodesForTheme restores data-source and removes data-processed', () => {
  const attrs = new Map([['data-processed', 'true']]);
  const node = {
    dataset: { source: 'graph TD; A-->B;' },
    textContent: '<svg>rendered</svg>',
    removeAttribute(name) {
      attrs.delete(name);
    },
    hasAttribute(name) {
      return attrs.has(name);
    },
  };

  app.prepareMermaidNodesForTheme([node]);
  assert.equal(node.hasAttribute('data-processed'), false);
  assert.equal(node.textContent, 'graph TD; A-->B;');
});

test('renderOfflineFallback escapes markdown content inside pre block', () => {
  const html = app.renderOfflineFallback('# Title\n<script>alert(1)</script>');
  assert.ok(html.includes('<pre>'));
  assert.ok(html.includes('&lt;script&gt;alert(1)&lt;/script&gt;'));
  assert.ok(!html.includes('<script>'));
});
