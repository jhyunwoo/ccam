import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { readdirSync, existsSync } from "node:fs";
import { join } from "node:path";

// Every built page, found on disk so new locales are covered automatically.
function pages(dir = "dist/client", prefix = ""): string[] {
  const out: string[] = [];
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    if (!e.isDirectory() || ["og", "assets", "fonts", "sitemaps", "_next", "404"].includes(e.name)) continue;
    const path = `${prefix}/${e.name}`;
    if (existsSync(join(dir, e.name, "index.html"))) out.push(path);
    out.push(...pages(join(dir, e.name), path));
  }
  return prefix ? out : ["/", ...out];
}

const sample = pages().filter((p, i, all) => !p.startsWith("/en/") || i < all.length); // all pages

async function errorsOn(page: Page, path: string): Promise<string[]> {
  const errors: string[] = [];
  page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
  page.on("pageerror", (e) => errors.push(e.message));
  const res = await page.goto(path);
  expect(res?.status(), path).toBe(200);
  await page.waitForLoadState("load");
  return errors;
}

for (const path of sample) {
  test(`${path} loads under the CSP, has no a11y violations, no sideways scroll`, async ({ page }) => {
    expect(await errorsOn(page, path)).toEqual([]);
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow, "horizontal overflow in px").toBeLessThanOrEqual(0);
    const axe = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze();
    const serious = axe.violations.filter((v) => v.impact === "serious" || v.impact === "critical");
    expect(serious.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`)).toEqual([]);
  });
}

test("a removed language's addresses reach the English page in one step", async ({ request }) => {
  for (const [from, to] of [["/hi", "/"], ["/hi/docs/faq/", "/en/docs/faq"], ["/hi/docs/faq", "/en/docs/faq"], ["/hi/features/", "/en/features"], ["/hi/docs/sharing/", "/en/features/share"], ["/hi/docs/faq.md", "/en/docs/faq.md"]]) {
    const res = await request.get(from, { maxRedirects: 0 });
    expect([res.status(), res.headers().location], from).toEqual([301, to]);
    expect((await request.get(to, { maxRedirects: 0 })).status(), to).toBe(200);
  }
});

test("no sideways scroll at 320 px", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 700 });
  for (const path of ["/", "/en/docs/commands", "/en/docs/sharing", "/en/features/launch", "/ko/features/share", "/en/features/usage", "/en/changelog", "/en/guides/claude-config-dir", "/th/features/share"]) {
    await page.goto(path);
    expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), path).toBeLessThanOrEqual(0);
  }
});

test("motion diagrams play, and stand still under reduced motion", async ({ page }) => {
  await page.goto("/en/docs/how-it-works");
  const fig = page.locator('[data-motion="launch"]');
  await expect(fig).toBeVisible();
  // The style attributes carry the timing; the CSP must have let them through.
  expect(await fig.evaluate((el) => getComputedStyle(el).getPropertyValue("--t").trim())).toBe("11s");
  const dot = fig.locator(".mo-pkt").first();
  expect(await dot.evaluate((el) => getComputedStyle(el).animationName)).toBe("mo-move");
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.reload();
  expect(await dot.evaluate((el) => getComputedStyle(el).animationName)).toBe("none");
  // At rest the dots are hidden and every box is drawn.
  expect(await dot.evaluate((el) => getComputedStyle(el).transform)).toMatch(/matrix\(0, 0, 0, 0/);
  expect(await fig.locator(".mo-box").count()).toBeGreaterThan(3);
});

const INSTALL = { unix: "curl -fsSL https://ccam.dev/install.sh | sh", windows: "irm https://ccam.dev/install.ps1 | iex" };

test("each install box shows one system's command and copies it", async ({ page, context, browserName }) => {
  test.skip(browserName !== "chromium");
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto("/");
  const boxes = page.locator(".install");
  await expect(boxes).toHaveCount(2); // the hero and the end of the page
  for (const box of await boxes.all()) {
    for (const [os, command] of Object.entries(INSTALL)) {
      await box.locator(`input[value="${os}"]`).check({ force: true });
      expect(await page.locator(".install input:checked").evaluateAll((els) => els.map((el) => (el as HTMLInputElement).value))).toEqual([os, os]); // the other box follows
      const button = box.locator(".copy:visible");
      await expect(button).toHaveCount(1);
      await expect(box.locator("code:visible").first()).toHaveText(command);
      await expect(button).toHaveAccessibleDescription(command);
      await button.click();
      await expect(button).toHaveText("Copied");
      await expect(page.locator("[data-copy-status]")).toHaveText("Copied");
      expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(command);
    }
  }
});

// Every animation that a script starts inside a copy button, in order.
const recordCopyMotion = (page: import("@playwright/test").Page) =>
  page.addInitScript(() => {
    const animate = Element.prototype.animate;
    const seen: string[] = ((window as any).copyMotion = []);
    Element.prototype.animate = function (frames: any, timing) {
      if (this.closest(".copy")) seen.push(Object.keys(frames)[0]);
      return animate.call(this, frames, timing);
    };
  });

test("a copied command fills the button like a gauge, which empties again", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await recordCopyMotion(page);
  await page.goto("/");
  const button = page.locator(".install .copy:visible").first();
  const done = button.locator(".done");
  const cut = () => done.evaluate((el) => getComputedStyle(el).clipPath);
  await expect(done).toBeHidden();
  const size = () => button.evaluate((el: HTMLElement) => [el.offsetWidth, el.offsetHeight]);
  const rest = await size();
  await button.click();
  await expect(button).toHaveText("Copied");
  await expect(done).toBeVisible();
  expect(await page.evaluate(() => (window as any).copyMotion)).toEqual(["width", "strokeDashoffset", "clipPath"]);
  await expect.poll(cut).toBe("none"); // full
  await expect(button).toHaveAccessibleName("Copied"); // said once
  await expect(done).toBeHidden({ timeout: 4000 });
  await expect(button).toHaveText("Copy");
  expect(await size()).toEqual(rest);
  // Clicking again and again, also while it empties, always ends at rest.
  for (const wait of [0, 90, 400, 1750, 60]) {
    await button.click();
    await page.waitForTimeout(wait);
  }
  await expect(button).toHaveText("Copied");
  await expect(done).toBeHidden({ timeout: 4000 });
  await expect(button).toHaveText("Copy");
  expect(await size()).toEqual(rest);
});

test("the button goes back to Copy without a jump", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  for (const width of [1280, 390]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/ko");
    await page.waitForTimeout(1300); // the first screen has landed
    // Every frame from the click until the button is at rest again.
    const frames = await page.evaluate(() => new Promise<{ off: number; clay: number; width: number }[]>((resolve) => {
      const b = document.querySelector<HTMLElement>(".install .copy")!, done = b.querySelector(".done")!, seen: { off: number; clay: number; width: number }[] = [];
      const until = performance.now() + 2600;
      const look = () => {
        const text = document.createRange();
        text.selectNode(b.firstChild!);
        const t = text.getBoundingClientRect(), box = b.getBoundingClientRect(), d = done.getBoundingClientRect();
        // clay: how far its start has moved out of the button, 0 to 1; 1 when it is gone
        seen.push({ off: Math.abs((t.left + t.right - box.left - box.right) / 2), clay: d.width ? Math.min(1, (d.left - box.left) / box.width) : 1, width: box.width });
        if (performance.now() < until) requestAnimationFrame(look);
        else resolve(seen);
      };
      b.click();
      requestAnimationFrame(look);
    }));
    expect(Math.max(...frames.map((f) => f.off)), "the label stays in the middle").toBeLessThan(1);
    const start = frames.findIndex((f) => f.clay > 0.01 && f.clay < 1);
    const back = frames.slice(start);
    expect(back.filter((f) => f.clay < 1).length, "frames in which the clay leaves").toBeGreaterThan(8);
    for (let i = 1; i < back.length; i++) {
      expect(back[i].clay, "the clay only leaves, and never flashes back").toBeGreaterThanOrEqual(back[i - 1].clay - 0.001);
      expect(back[i].width).toBeLessThanOrEqual(back[i - 1].width + 0.6);
    }
  }
});

test("a button that goes back does not silence the one clicked after it", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto("/");
  const status = page.locator("[data-copy-status]");
  const [first, second] = await page.locator(".install .copy:visible").all();
  await first.click();
  await expect(status).toHaveText("Copied");
  await page.waitForTimeout(900);
  await second.evaluate((el: HTMLElement) => el.click());
  await expect(first.locator(".done")).toBeHidden({ timeout: 4000 });
  await expect(second.locator(".done")).toBeVisible();
  await expect(status).toHaveText("Copied", { timeout: 1 });
  await expect(status).toHaveText("", { timeout: 4000 });
});

test("copying never changes the install box's height, however long the word for it is", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  for (const width of [1280, 390]) {
    await page.setViewportSize({ width, height: 900 });
    for (const path of ["/vi", "/ja", "/ru", "/ko"]) {
      await page.goto(path);
      const box = page.locator(".install .cmd:visible").first();
      const height = () => box.evaluate((el) => el.getBoundingClientRect().height);
      const before = await height();
      await box.locator(".copy").click();
      await expect(box.locator(".done")).toBeVisible();
      expect(await height(), `${path} at ${width}`).toBe(before);
      await expect.poll(() => box.locator(".done").evaluate((el) => getComputedStyle(el).clipPath)).toBe("none");
      expect(await height(), `${path} at ${width}`).toBe(before);
    }
  }
});

test("under reduced motion a copied command shows the full gauge at once", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.emulateMedia({ reducedMotion: "reduce" });
  await recordCopyMotion(page);
  await page.goto("/");
  const button = page.locator(".install .copy:visible").first();
  await button.click();
  await expect(button.locator(".done")).toBeVisible();
  await expect(button).toHaveText("Copied");
  await expect(button.locator(".done")).toBeHidden({ timeout: 4000 });
  await expect(button).toHaveText("Copy");
  expect(await page.evaluate(() => (window as any).copyMotion)).toEqual([]);
});

test("a copy that fails selects the command and says how to copy it", async ({ page }) => {
  await page.addInitScript(() => Object.defineProperty(navigator, "clipboard", { value: { writeText: () => Promise.reject(new Error("denied")) } }));
  await page.goto("/");
  const box = page.locator(".install").first();
  await box.locator('input[value="unix"]').check({ force: true });
  await box.locator(".copy:visible").click();
  await expect(box.locator(".copy:visible")).toHaveText(/^Press (⌘C|Ctrl\+C)$/);
  await expect(box.locator(".copy:visible .done")).toBeHidden(); // no check for what did not happen
  await expect(page.locator("[data-copy-status]")).toHaveText(/^Press /);
  expect(await page.evaluate(() => getSelection()!.toString().trim())).toBe(INSTALL.unix);
});

test("Windows visitors see their command first", async ({ browser }) => {
  const ctx = await browser.newContext();
  await ctx.addInitScript(() => Object.defineProperty(navigator, "platform", { value: "Win32" }));
  const page = await ctx.newPage();
  await page.goto("/");
  await expect(page.locator(".install code:visible").first()).toHaveText(INSTALL.windows);
  await ctx.close();
});

test("the copy button has its room before the script runs", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.route("**/assets/site.*.js", (r) => r.abort());
  await page.goto("/");
  const height = () => page.locator(".install .cmd").first().evaluate((el) => el.getBoundingClientRect().height);
  const before = await height();
  await page.unroute("**/assets/site.*.js");
  await page.reload();
  await expect(page.locator(".install .copy:visible").first()).toBeVisible();
  expect(await height()).toBe(before);
});

test("the install command can be read in full on a phone", async ({ page }) => {
  for (const width of [320, 390]) {
    await page.setViewportSize({ width, height: 844 });
    await page.goto("/");
    for (const code of await page.locator(".install .cmd code:visible").all()) {
      expect(await code.evaluate((el) => el.scrollWidth - el.clientWidth), `${width}px`).toBeLessThanOrEqual(0);
    }
  }
});

test("the first screen is short, and the last says what the installer does", async ({ page, request }) => {
  await page.goto("/");
  // The headline, the lede, the command and one button; everything about installing is beside the command at the end.
  const hero = page.locator(".hero");
  await expect(hero.locator("p")).toHaveCount(2);
  await expect(hero.locator("p").last()).toHaveText("Get started");
  await expect(hero.getByRole("link")).toHaveCount(1);
  const end = page.locator("section:has(.facts)");
  await expect(end.getByRole("heading")).toHaveCount(0); // it needs no title: it is the end of the page
  for (const part of ["SHA-256", "~/.claude", "ccam uninstall", "ccam add"]) await expect(end).toContainText(part);
  await expect(page.locator(".site-footer")).toContainText("unofficial");
  // Most visitors are signed in already: they register that account instead of signing in again.
  await expect(end).toContainText("ccam import");
  // The shortcut in the demo is one the visitor creates; the command beside it always works.
  await expect(page.locator(".pane.work .say")).toContainText("ccam work");
  // Continuing stays among accounts of the same kind, so company work does not reach a personal plan.
  await expect(page.locator(".strengths > li").nth(2)).toContainText("same kind");
  await expect(page.locator("ol.steps > li").nth(2)).toContainText("same kind");
  // The limit claim carries its condition, linked to the answer about terms.
  const terms = page.locator('.strengths a[href*="/en/docs/faq#"]');
  await expect(terms).toHaveCount(1);
  const [path, id] = (await terms.getAttribute("href"))!.split("#");
  expect(await (await request.get(path)).text()).toContain(`id="${id}"`);
});

// What the field behind the first screen shows, read in the frame that drew it: how many pixels are
// painted on each side, how many inside the text's boxes, the brightest value on the start side and a
// sum that changes when anything moves. A theme repaints the field first, which a still one needs.
const readField = (page: Page, theme?: "light" | "dark") =>
  page.locator("[data-field]").evaluate(async (el, theme) => {
    const c = el as HTMLCanvasElement;
    const shot = document.createElement("canvas");
    shot.width = c.width;
    shot.height = c.height;
    const ctx = shot.getContext("2d", { willReadFrequently: true })!;
    if (theme) document.documentElement.dataset.theme = theme;
    await (theme ? null : new Promise((r) => requestAnimationFrame(r)));
    ctx.drawImage(c, 0, 0);
    const { data } = ctx.getImageData(0, 0, c.width, c.height);
    const box = c.getBoundingClientRect();
    const scale = c.width / box.width;
    const texts = [...document.querySelectorAll(".hero h1 .w, .hero .lede code, .hero .cmd, .hero .then .pill, .site-header .brand, .site-nav, .actions")].map((x) => x.getBoundingClientRect()).filter((r) => r.width);
    const out = { start: 0, end: 0, text: 0, bright: 0, sum: 0 };
    for (let y = 0; y < c.height; y += 2) {
      for (let x = 0; x < c.width; x += 2) {
        const a = data[(y * c.width + x) * 4 + 3];
        if (!a) continue;
        out[x < c.width / 2 ? "start" : "end"]++;
        if (x < c.width / 2) out.bright = Math.max(out.bright, (data[(y * c.width + x) * 4] * a) / 255);
        out.sum = (out.sum * 31 + a * (x + 1) + y) % 1e9;
        const px = box.left + x / scale, py = box.top + y / scale;
        if (texts.some((r) => px > r.left && px < r.right && py > r.top && py < r.bottom)) out.text++;
      }
    }
    return out;
  }, theme);

test("the field behind the first screen moves on both sides and leaves the text clear", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator("[data-field]")).toHaveAttribute("data-field", "moving");
  await page.waitForTimeout(3000); // the two sides have parted
  const one = await readField(page);
  expect(one.start).toBeGreaterThan(200);
  expect(one.end).toBeGreaterThan(200);
  expect(one.text).toBe(0);
  await page.waitForTimeout(400);
  expect((await readField(page)).sum).not.toBe(one.sum);
});

test("the field comes to rest within five seconds, and moves again only for the pointer", async ({ page }) => {
  // WCAG 2.2.2: what starts by itself and lasts longer than five seconds needs a way to stop it.
  await page.addInitScript(() => {
    const times: number[] = ((window as any).draws = []);
    const draw = WebGL2RenderingContext.prototype.drawArraysInstanced;
    WebGL2RenderingContext.prototype.drawArraysInstanced = function (...a) {
      times.push(performance.now());
      return draw.apply(this, a);
    };
  });
  const draws = () => page.evaluate(() => (window as any).draws as number[]);
  const field = page.locator("[data-field]");
  await page.mouse.move(40, 300); // a pointer that only lies there does not keep it going
  await page.goto("/");
  await expect(field).toHaveAttribute("data-field", "moving");
  await expect(field).toHaveAttribute("data-field", "resting", { timeout: 8000 });
  const first = await draws();
  expect(first.at(-1)! - first[0]).toBeLessThan(5000);
  // Scrolling away and back does not start it again.
  await page.evaluate(() => scrollTo(0, document.body.scrollHeight));
  await page.waitForTimeout(300);
  await page.evaluate(() => scrollTo(0, 0));
  await page.waitForTimeout(300);
  expect((await draws()).length).toBeLessThanOrEqual(first.length + 1); // one repaint out of sight
  await expect(field).toHaveAttribute("data-field", "resting");
  // The pointer wakes it, and it rests again once the pointer does.
  await page.mouse.move(60, 320);
  await expect(field).toHaveAttribute("data-field", "moving");
  await expect(field).toHaveAttribute("data-field", "resting", { timeout: 5000 });
  expect((await draws()).length).toBeGreaterThan(first.length + 10);
});

test("the headline's letters are whole in every script", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  for (const code of ["", "ar", "th", "vi"]) {
    await page.goto(`/${code}`);
    await page.evaluate(() => document.fonts.ready);
    // The field and the texts below stay out of the picture; the CSSOM is open to scripts under the CSP.
    await page.evaluate(() => document.querySelectorAll<HTMLElement>(".field, .hero .focus-in, .lang-banner").forEach((e) => (e.style.visibility = "hidden")));
    const box = (await page.locator(".hero h1").boundingBox())!;
    const shot = async () => (await page.screenshot({ clip: { x: 0, y: box.y - 40, width: page.viewportSize()!.width, height: box.height + 80 } })).toString("base64");
    const clipped = await shot();
    await page.evaluate(() => document.querySelectorAll<HTMLElement>(".hero h1 .w").forEach((e) => (e.style.overflow = "visible")));
    const cut = await page.evaluate(async ([a, b]) => {
      const pixels = async (png: string) => {
        const image = new Image();
        image.src = `data:image/png;base64,${png}`;
        await image.decode();
        const c = document.createElement("canvas");
        c.width = image.width;
        c.height = image.height;
        const g = c.getContext("2d")!;
        g.drawImage(image, 0, 0);
        return g.getImageData(0, 0, c.width, c.height).data;
      };
      const [x, y] = [await pixels(a), await pixels(b)];
      return x.reduce((n, v, i) => n + (i % 4 === 0 && Math.abs(v - y[i]) > 40 ? 1 : 0), 0);
    }, [clipped, await shot()]);
    expect(cut, `pixels cut off on /${code}`).toBe(0);
  }
});

test("the field is a still picture under reduced motion, in both themes", async ({ page }) => {
  await page.addInitScript(() => {
    const draw = WebGL2RenderingContext.prototype.drawArraysInstanced;
    WebGL2RenderingContext.prototype.drawArraysInstanced = function (...a) {
      document.documentElement.dataset.draws = String(Number(document.documentElement.dataset.draws ?? 0) + 1);
      return draw.apply(this, a);
    };
  });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  await expect(page.locator("[data-field]")).toHaveAttribute("data-field", "still");
  await page.evaluate(() => document.fonts.ready);
  const draws = () => page.locator("html").getAttribute("data-draws");
  const before = await draws();
  await page.waitForTimeout(500);
  expect(await draws()).toBe(before);
  for (const theme of ["dark", "light"] as const) {
    const seen = await readField(page, theme);
    expect(seen.start).toBeGreaterThan(200);
    expect(seen.end).toBeGreaterThan(200);
    expect(seen.text).toBe(0);
    if (theme === "dark") expect(seen.bright).toBeGreaterThan(100);
    else expect(seen.bright).toBeLessThan(20); // ink
  }
});

test("the demo is complete from the start and moves for under two seconds", async ({ page }) => {
  await page.goto("/");
  const demo = page.locator("[data-demo]");
  const text = () => demo.evaluate((el) => el.textContent!);
  for (const part of ["ccwork", "ccpersonal", "ccam usage", "72%", "8%", "Most headroom: work"]) expect(await text()).toContain(part);
  // Off screen it may wait in its starting pose; in view it settles and stays.
  await demo.scrollIntoViewIfNeeded();
  await page.waitForTimeout(2000);
  expect(await demo.evaluate((el) => el.getAnimations({ subtree: true }).filter((a) => a.timeline === document.timeline && a.playState === "running").length)).toBe(0);
  expect(await demo.evaluate((el) => [...el.querySelectorAll(".fill, .pane .term")].map((x) => getComputedStyle(x).transform).filter((t) => t !== "none" && t !== "matrix(1, 0, 0, 1, 0, 0)"))).toEqual([]);
});

test("the first screen and its field fill the whole screen", async ({ page }) => {
  for (const [width, height] of [[1440, 900], [2560, 1440], [820, 1180], [412, 915], [390, 664]]) {
    await page.setViewportSize({ width, height });
    for (const path of ["/", "/ko", "/ar"]) {
      await page.goto(path);
      const at = await page.evaluate(() => {
        const field = document.querySelector("[data-field]")!.getBoundingClientRect();
        return { top: field.top, bottom: field.bottom, left: field.left, right: field.right, next: document.querySelector(".demo-section")!.getBoundingClientRect().top, width: document.documentElement.clientWidth };
      });
      const where = `${path} at ${width}x${height}`;
      expect(at.top, where).toBe(0);
      expect(at.left, where).toBe(0);
      expect(at.right, where).toBe(at.width);
      expect(at.bottom, where).toBeGreaterThanOrEqual(height);
      expect(at.next, where).toBeGreaterThanOrEqual(height);
    }
  }
});

test("the header is one height and never wider than the screen, whatever the language calls things", async ({ page }) => {
  for (const [path, width, height] of [["/uk", 390, 664], ["/uk", 384, 640], ["/pt-br", 844, 390], ["/pt-br", 768, 1024]] as const) {
    await page.setViewportSize({ width, height });
    await page.goto(path);
    expect(await page.evaluate(() => [document.querySelector(".site-header")!.getBoundingClientRect().height, document.documentElement.scrollWidth]), `${path} at ${width}`).toEqual([64, width]);
  }
});

test("docs use the screen: the list at its edge, the text as wide as it reads well", async ({ page }) => {
  // iPads and MacBooks at their default sizes; [width, height, least width of the text]
  for (const [width, height, least] of [[820, 1180, 500], [1024, 1366, 680], [1180, 820, 740], [1366, 1024, 740], [1440, 900, 740], [1512, 982, 740], [1728, 1117, 740]]) {
    await page.setViewportSize({ width, height });
    for (const path of ["/en/features/usage", "/ko/docs/commands", "/ar/docs/install"]) {
      await page.goto(path);
      const at = await page.evaluate(() => {
        const box = (s: string) => document.querySelector(s)!.getBoundingClientRect();
        const start = (r: DOMRect) => (document.documentElement.dir === "rtl" ? innerWidth - r.right : r.left);
        return { list: start(box(".sidebar a")), brand: start(box(".site-header .brand")), text: box(".article").width, most: parseFloat(getComputedStyle(document.querySelector(".article")!).maxInlineSize), over: document.documentElement.scrollWidth - innerWidth };
      });
      const where = `${path} at ${width}`;
      expect(at.list, where).toBeLessThanOrEqual(16);
      expect(at.brand - at.list, where).toBe(12); // the brand stands over the list's labels
      expect(at.text, where).toBeGreaterThanOrEqual(Math.floor(Math.min(least, at.most))); // the measure is in letters, and Arabic's are narrower
      expect(at.most, where).toBeLessThanOrEqual(760);
      expect(at.over, where).toBe(0);
    }
  }
});

test("the header hides what scrolls under it", async ({ page }) => {
  await page.goto("/");
  await page.evaluate(() => scrollTo(0, 200)); // at the very top the field shows behind it
  expect(await page.locator(".site-header").evaluate((el) => getComputedStyle(el).backgroundColor)).toMatch(/^rgb\(/);
});

test("theme toggle switches and remembers the theme", async ({ page }) => {
  await page.goto("/");
  const toggle = page.locator("[data-theme-toggle]");
  const bg = () => page.evaluate(() => getComputedStyle(document.body).backgroundColor);
  const before = await bg();
  await toggle.click();
  const after = await bg();
  expect(after).not.toBe(before);
  await page.reload();
  expect(await bg()).toBe(after);
  await page.locator("[data-theme-toggle]").click();
  expect(await bg()).toBe(before);
});

test("keyboard: skip link, language picker, nav", async ({ page }) => {
  await page.goto("/en/docs/install");
  await page.keyboard.press("Tab");
  await expect(page.locator(".skip")).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/#main$/);
  const summary = page.locator(".picker > summary");
  await summary.focus();
  await page.keyboard.press("Enter");
  await expect(page.locator(".picker")).toHaveAttribute("open", "");
  await expect(page.locator("#lang-list a").first()).toBeVisible();
  for (const name of ["Docs", "FAQ"]) {
    const href = await page.locator(".site-nav a", { hasText: name }).getAttribute("href");
    expect((await page.request.get(href!)).status(), name).toBe(200);
  }
});

test("language banner suggests the reader's language when the page exists in it", async ({ browser }) => {
  const other = pages().find((p) => /^\/(ko|ja|de|es)$/.test(p));
  test.skip(!other, "only English is built");
  const lang = other!.slice(1);
  const ctx = await browser.newContext({ locale: lang });
  const page = await ctx.newPage();
  await page.goto("/");
  await expect(page.locator("#lang-banner")).toBeVisible();
  await expect(page.locator("[data-banner-link]")).toHaveAttribute("href", other!);
  await page.locator("[data-banner-dismiss]").click();
  await page.reload();
  await expect(page.locator("#lang-banner")).toBeHidden();
  await ctx.close();
});

test("the language banner never covers what has keyboard focus", async ({ browser }) => {
  test.skip(!pages().includes("/es"), "only English is built");
  for (const [path, width, height] of [["/", 1280, 720], ["/", 320, 640], ["/en/docs/faq", 1280, 720]] as const) {
    const ctx = await browser.newContext({ locale: "es-ES", viewport: { width, height } }); // the text takes two lines
    const page = await ctx.newPage();
    await page.goto(path);
    await expect(page.locator("#lang-banner")).toBeVisible();
    const covered: string[] = [];
    for (let i = 0; i < 70; i++) {
      await page.keyboard.press("Tab");
      const hit = await page.evaluate(() => {
        const el = document.activeElement!, banner = document.getElementById("lang-banner")!;
        if (el === document.body) return "end";
        if (banner.contains(el)) return "";
        const b = banner.getBoundingClientRect();
        return [...el.getClientRects()].some((a) => a.bottom > b.top + 1 && a.top < b.bottom && a.right > b.left && a.left < b.right) ? el.textContent!.trim() : "";
      });
      if (hit === "end") break;
      if (hit) covered.push(hit);
    }
    expect(covered, `${path} at ${width}px`).toEqual([]);
    await ctx.close();
  }
});

test("an old address with the slash moves to the one without it in one step", async ({ request }) => {
  for (const [from, to] of [["/ko/", "/ko"], ["/ko/features/", "/ko/features"], ["/en/docs/install/", "/en/docs/install"], ["/ko/docs/sharing/", "/ko/features/share"], ["/ko/docs/sharing", "/ko/features/share"], ["/en/", "/"]]) {
    const res = await request.get(from, { maxRedirects: 0 });
    expect(res.status(), from).toBe(301);
    expect(res.headers().location, from).toBe(to);
  }
  for (const path of ["/ko", "/ko/features", "/ko/features/dashboard", "/ko/index.md", "/ko/features/dashboard.md"]) {
    expect((await request.get(path, { maxRedirects: 0 })).status(), path).toBe(200);
  }
});

test("404 page", async ({ page }) => {
  const res = await page.goto("/en/docs/nope");
  expect(res?.status()).toBe(404);
  await expect(page.locator("h1")).toHaveText("Page not found");
});

test("mobile menu opens, lists the sections and closes with Escape", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/en/docs/install");
  await page.locator(".menu > summary").click();
  await expect(page.locator(".menu-panel a").first()).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.locator(".menu")).not.toHaveAttribute("open", "");
});

test("on this page links to every section heading", async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/en/docs/commands");
  const links = page.locator(".toc-rail a");
  await expect(links.first()).toBeVisible();
  for (const href of await links.evaluateAll((as) => as.map((a) => a.getAttribute("href")!))) {
    await expect(page.locator(href)).toHaveCount(1);
  }
});

test("docs sidebar lists the groups in reading order, and next crosses groups", async ({ page }) => {
  await page.goto("/en/docs/skills");
  await expect(page.locator(".sidebar .group-title")).toHaveText(["Getting started", "Core features", "How it works", "More features", "Guides", "Reference", "Blog"]);
  await expect(page.locator(".pager .next")).toHaveAttribute("href", "/en/features/accounts");
});

test("search finds a section and opens it", async ({ page }) => {
  await page.goto("/en/docs/install");
  const dialog = page.locator("dialog.search");
  await expect(dialog).toBeHidden();
  await page.keyboard.press("Control+k");
  await expect(dialog).toBeVisible();
  const input = dialog.getByRole("combobox");
  await expect(input).toBeFocused();
  await input.fill("statusline install");
  const first = dialog.getByRole("option").first();
  await expect(first).toBeVisible();
  await expect(first).toHaveAttribute("aria-selected", "true");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/en\/(features|docs)\/[a-z-]+#[a-z0-9-]+$/);
  const id = decodeURIComponent(new URL(page.url()).hash.slice(1));
  await expect(page.locator(`[id="${id}"]`)).toHaveCount(1);
});

test("search says when nothing matches, and closes with Escape", async ({ page }) => {
  await page.goto("/ko/docs/install");
  await page.locator("[data-search-open]").click();
  const dialog = page.locator("dialog.search");
  await dialog.getByRole("combobox").fill("zzzzqqq");
  await expect(dialog.getByRole("status")).toHaveText("검색 결과가 없습니다");
  await dialog.getByRole("combobox").fill("공유");
  await expect(dialog.getByRole("option").first()).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
});

test("search says when it cannot load, and tries again", async ({ page }) => {
  let block = true;
  await page.route("**/search/en.json", (r) => (block ? r.abort() : r.continue()));
  await page.goto("/en/docs/install");
  await page.locator("[data-search-open]").click();
  const dialog = page.locator("dialog.search");
  await dialog.getByRole("combobox").fill("limit");
  await expect(dialog.getByRole("status")).toHaveText(/could not load/);
  await expect(dialog.getByRole("link")).toHaveAttribute("href", "/en/docs");
  block = false;
  await dialog.getByRole("combobox").fill("limits");
  await expect(dialog.getByRole("option").first()).toBeVisible();
  await expect(dialog.getByRole("status")).toHaveText("");
});

test("the home page lists ccam's strengths, each leading to a page that explains it", async ({ page, request }) => {
  await page.goto("/");
  const section = page.getByRole("region", { name: "What ccam does well" });
  await expect(section.getByRole("heading", { level: 3 })).toHaveCount(7);
  await expect(section.getByRole("heading", { level: 4 })).toHaveCount(3);
  const hrefs = await section.getByRole("link").evaluateAll((as) => as.map((a) => a.getAttribute("href")!));
  expect(new Set(hrefs).size).toBe(8); // seven pages and the FAQ answer about terms
  expect(hrefs).toContain("/en/guides/herdr");
  for (const href of hrefs) expect((await request.get(href)).status(), href).toBe(200);
});
