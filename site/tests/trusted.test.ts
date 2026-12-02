import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { Marked } from "marked";
import { attr, safeNotes } from "../lib/trusted.ts";

const render = (md: string) => safeNotes(new Marked().parse(md, { async: false }) as string);

test("release notes keep the Markdown that marked writes", () => {
  const html = "<h3>New</h3>\n<ul>\n<li>Use <code>ccam rename agent &lt;new-name&gt;</code> (<a href=\"https://github.com/jhyunwoo/ccam\">repo</a>)</li>\n</ul>\n";
  assert.equal(safeNotes(html), html);
  assert.equal(render("```sh\nccam update\n```"), '<pre><code class="language-sh">ccam update\n</code></pre>\n');
});

test("the published changelog is unchanged by the filter", () => {
  for (const r of JSON.parse(readFileSync("data/changelog.json", "utf8")) as { tag: string; notes: string }[]) {
    assert.equal(safeNotes(r.notes), r.notes, r.tag);
  }
});

test("release notes cannot carry markup of their own", () => {
  for (const md of [
    '<script>try{var t=localStorage}catch(e){};alert(1)</script>',
    '- fix: <script >alert(1)</script>',
    '<script type="speculationrules">alert(1)</script>',
    '<img src=x onerror=alert(1)>',
    '<meta http-equiv="refresh" content="0;url=https://example.com">',
    '<a href="https://example.com" onclick="alert(1)">x</a>',
    '<p onmouseover="alert(1)">x</p>',
    "<SCRIPT>alert(1)</SCRIPT>",
    "<iframe src=https://example.com></iframe>",
    "<style>body{display:none}</style>",
    "<svg/onload=alert(1)>",
    "[x](javascript:alert(1))",
    "[x](http://example.com)",
    "[x](data:text/html,<script>alert(1)</script>)",
    '[x](https://example.com "a title")',
    "![x](https://example.com/pixel.png)",
  ]) {
    const out = render(md);
    const tags = out.match(/<[^>]*>/g) ?? [];
    for (const tag of tags) assert.match(tag, /^<\/?(p|ul|li|a)>$/, `${md} → ${out}`);
  }
  assert.equal(render("[x](https://example.com/a?b=1&c=2)"), '<p><a href="https://example.com/a?b=1&amp;c=2">x</a></p>\n');
});

test("attribute values cannot close their quotes", () => {
  assert.equal(attr('a" onclick="x'), "a&quot; onclick=&quot;x");
  assert.equal(attr("/docs/install#a&amp;b"), "/docs/install#a&amp;b");
  assert.equal(attr("https://example.com/?a=1&b=<2>"), "https://example.com/?a=1&amp;b=&lt;2&gt;");
});
