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
      ok((await l('#days [data-date]').count()) === 31, 'March grid mounted');
      const d = (k) => '[data-date="' + k + '"]';
      await layout();
      eq(await txt('#current'), '2', 'yesterday grace crosses leap February');
      eq(await txt('#longest'), '2', 'initial record');
      const boxes = await Promise.all(
        ['2024-03-01', '2024-03-04', '2024-03-05', '2024-03-08'].map((k) =>
          l(d(k)).boundingBox()
        )
      );
      ok(
        Math.abs(boxes[0].x - boxes[3].x) < 2 &&
          Math.abs(boxes[0].x - boxes[1].x - 4 * (boxes[2].x - boxes[1].x)) < 6 &&
          Math.abs(boxes[0].width - boxes[2].width) < 2 &&
          boxes[1].y > boxes[0].y,
        'Friday correctly aligned after four empty slots'
      );
      await press(d('2024-03-01'), 'ArrowLeft');
      eq(await txt('#month'), '2024-02', 'open previous month');
      ok(await focused(d('2024-02-29')), 'leap day focus');
      await press(d('2024-02-29'), 'ArrowUp');
      ok(await focused(d('2024-02-22')), 'seven-day step');
      await press(d('2024-02-22'), 'ArrowDown');
      await press(d('2024-02-29'), 'ArrowRight');
      await press(d('2024-03-01'), 'Space');
      eq(await txt('#current'), '3', 'today links previous month');
      await click(d('2024-03-02'));
      eq(await txt('#longest'), '5', 'future mark participates in best');
      eq(await txt('#current'), '3', 'future excluded from current');
      await press(d('2024-03-02'), 'ArrowLeft');
      await press(d('2024-03-01'), 'Enter');
      eq(await txt('#current'), '2', 'unmark today falls back');
      await press(d('2024-03-01'), 'ArrowLeft');
      await press(d('2024-02-29'), 'Enter');
      eq(await txt('#current'), '0', 'older chain no grace');
      await reload();
      eq(
        await attrs('#days [tabindex="0"]', 'data-date'),
        ['2024-03-01'],
        'focus date resets'
      );
      eq(await attr(d('2024-03-02'), 'aria-pressed'), 'true', 'future saved');
      eq(await txt('#current'), '0', 'updated marks persisted');

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
