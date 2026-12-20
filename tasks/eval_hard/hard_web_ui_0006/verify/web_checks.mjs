// The repository runner invokes run() only on its first page. Explicitly reset the
// origin and repeat the entire interaction (not just the overflow check) at both widths.
export async function run(page, { targetUrl, expect }) {
  const failures = [];
  for (const [width, height] of [
    [1280, 800],
    [390, 844]
  ]) {
    await page.setViewportSize({ width, height });
    await page.evaluate(() => {
      localStorage.clear();
      sessionStorage.clear();
    });
    await page.goto(targetUrl, { waitUntil: 'load' });
    const l = (s) => page.locator(s);
    const click = (s) => l(s).click();
    const fill = (s, v) => l(s).fill(v);
    const press = (s, k) => l(s).press(k);
    const txt = async (s) => (await l(s).innerText()).trim();
    const val = (s) => l(s).inputValue();
    const attr = (s, k) => l(s).getAttribute(k);
    const attrs = (s, k) =>
      l(s).evaluateAll((xs, key) => xs.map((x) => x.getAttribute(key)), k);
    const focused = (s) => l(s).evaluate((n) => n === document.activeElement);
    const reload = () => page.reload({ waitUntil: 'load' });
    const eq = (a, b, msg) =>
      expect.equal(JSON.stringify(a), JSON.stringify(b), width + ' ' + msg);
    const ok = (yes, msg) => expect.ok(yes, width + ' ' + msg);
    async function layout() {
      const r = await page.evaluate(() => {
        const rect = (id) => {
          const e = document.getElementById(id);
          if (!e) return null;
          const b = e.getBoundingClientRect();
          return [b.left, b.top, b.right, b.bottom, b.width, b.height];
        };
        return {
          panels: [rect('work'), rect('inspector')],
          width: document.documentElement.scrollWidth
        };
      });
      const [a, b] = r.panels;
      ok(
        r.width <= width + 1 &&
          [a, b].every(
            (v) => v && v[4] >= 80 && v[5] >= 20 && v[0] >= -1 && v[2] <= width + 1
          ),
        'visible panels, no horizontal overflow'
      );
      ok(
        width >= 1000
          ? a[2] <= b[0] + 1 && Math.min(a[3], b[3]) > Math.max(a[1], b[1])
          : a[3] <= b[1] + 1 && Math.min(a[2], b[2]) > Math.max(a[0], b[0]),
        'panels change between adjacent and stacked'
      );
    }
    try {
      await layout();
      const c = (k) => '[data-cell="' + k + '"]',
        cl = (k) => '[data-clue="' + k + '"]';
      eq(await txt('#active'), 'H1', 'initial clue');
      await click(cl('V2'));
      ok(await focused(c('0:1')), 'select clue starts at gap');
      await press(c('0:1'), 'a');
      eq(await txt(c('0:1')), 'A', 'uppercase');
      ok(await focused(c('1:1')), 'advance vertical');
      await press(c('1:1'), 'Backspace');
      eq(await txt(c('0:1')), '', 'blank backspace edits previous');
      ok(await focused(c('0:1')), 'backspace moves');
      await press(c('0:1'), 'K');
      await click(c('1:2'));
      eq(await txt('#active'), 'V3', 'new intersection preserves direction');
      await click(c('1:2'));
      eq(await txt('#active'), 'H2', 'repeat rotates');
      await click(c('0:3'));
      eq(await txt('#active'), 'V4', 'single word fallback');
      await click(cl('H1'));
      await press(c('0:0'), 'b');
      await click(cl('V2'));
      ok(await focused(c('1:1')), 'skip filled crossing');
      await press(c('1:1'), 'p');
      await press(c('2:1'), 'r');
      ok(await focused(c('2:1')), 'no wrap beyond word');
      await press(c('2:1'), 'Backspace');
      ok(await focused(c('2:1')), 'filled backspace stays');
      await reload();
      eq(await txt('#active'), 'H1', 'nonpersistent editing orientation');
      eq(await attrs('#board [tabindex="0"]', 'data-cell'), ['0:0'], 'roving reset');
      eq(await txt(c('1:1')), 'P', 'shared cell persists');
      const b = await Promise.all(
        ['0:0', '0:1', '0:3', '1:0'].map((k) => l(c(k)).boundingBox())
      );
      ok(
        b[2].x - b[0].x > 2 * (b[1].x - b[0].x) + 2 &&
          Math.abs(b[3].x - b[0].x) < 2 &&
          b[3].y > b[0].y + 2,
        'blocked slot not collapsed'
      );

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
