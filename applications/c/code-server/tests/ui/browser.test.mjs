import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

const skip = process.env.FUTRX_BROWSER_TEST !== "1";

test(
  "settings popup isolates mounts and supports keyboard saves and recovery",
  { skip },
  async (t) => {
    const { chromium } = await import("playwright");
    const browser = await chromium.launch();
    t.after(() => browser.close());
    const page = await browser.newPage({
      viewport: { width: 320, height: 640 },
    });
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    const { ui } = JSON.parse(
      await readFile(new URL("../../application.json", import.meta.url)),
    );
    await page.route("**/*", async (route) => {
      const path = new URL(route.request().url()).pathname;
      if (path === "/")
        return route.fulfill({
          contentType: "text/html",
          body: `<!doctype html><style>
      :root { --fg: 22 22 22; --bg-inset-rgb: 245 245 245; --accent-blue: 10 70 170; }
      @media (prefers-color-scheme: dark) { :root { --fg: 233 233 233; --bg-inset-rgb: 20 20 20; } }
      </style><link rel="stylesheet" href="/${ui.styles[0]}"><main></main>`,
        });
      if (!/^\/(scripts|style)\//.test(path)) return route.abort();
      return route.fulfill({
        contentType: path.endsWith(".js") ? "text/javascript" : "text/css",
        body: await readFile(new URL("../../ui" + path, import.meta.url)),
      });
    });
    await page.goto("https://remote.test/");
    await page.evaluate(async (entry) => {
      const { default: activate } = await import("/" + entry);
      window.requests = [];
      activate({
        slots: {},
        files: { registerOpener() {} },
        ui: {
          addIconButton() {},
          addButton(_, action) {
            window.show = (id) => action.onClick({ instance: { id } });
          },
          openPopup({ mount }) {
            window.dismiss = mount(document.querySelector("main"));
          },
        },
        backend: {
          call: (path, options) =>
            new Promise((resolve, reject) => {
              requests.push({ path, options, resolve, reject });
            }),
        },
      });
      show("first");
    }, ui.entry);
    const input = page.getByLabel("VS Code settings.json");
    const save = page.getByRole("button", { name: "Save settings" });
    const status = page.getByRole("status");
    assert.ok(await save.isDisabled());
    await page.evaluate(() => {
      window.previous = document.querySelector("textarea");
      dismiss();
      show("second");
      requests[1].resolve({ settings: "{}" });
      requests[0].resolve({ settings: "stale" });
    });
    assert.equal(await page.evaluate(() => previous.value), "");
    assert.equal(await input.inputValue(), "{}");
    for (const [theme, color] of [
      ["light", "rgb(22, 22, 22)"],
      ["dark", "rgb(233, 233, 233)"],
    ]) {
      await page.emulateMedia({ colorScheme: theme });
      assert.equal(
        await input.evaluate((el) => getComputedStyle(el).color),
        color,
      );
      assert.ok(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      );
    }
    await input.fill("null");
    await page.keyboard.press("Tab");
    assert.ok(await save.evaluate((el) => el.matches(":focus-visible")));
    await page.keyboard.press("Enter");
    assert.match(await status.textContent(), /JSON object/);
    assert.equal(await page.evaluate(() => requests.length), 2);
    await input.fill('{"editor.fontSize":16}');
    await save.click();
    assert.ok(await save.isDisabled());
    assert.equal(await input.isEditable(), false);
    assert.deepEqual(await page.evaluate(() => requests[2].options), {
      instanceId: "second",
      method: "POST",
      body: { settings: '{"editor.fontSize":16}' },
    });
    await page.evaluate(() => requests[2].reject(Error("Try again")));
    assert.equal(await status.textContent(), "Try again");
    assert.ok(await input.isEditable());
    await save.click();
    await page.evaluate(() => requests[3].resolve({ settings: "{}" }));
    assert.equal(await status.textContent(), "Settings saved.");
    await save.click();
    await page.evaluate(() => {
      dismiss();
      requests[4].resolve({ settings: "late" });
      show("third");
      requests[5].reject(Error("Offline"));
    });
    assert.match(await status.textContent(), /Offline/);
    assert.ok(await save.isDisabled());
    assert.deepEqual(errors, []);
  },
);
