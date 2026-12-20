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
      const s = (id) => 'button[data-seat="' + id + '"]',
        picks = () => attrs('#seats [aria-pressed=true]', 'data-seat');
      eq(await l('#seats button').count(), 12, 'complete chart');
      const boxes = await l('#seats button').evaluateAll((nodes) =>
        nodes.map((n) => {
          const b = n.getBoundingClientRect();
          return [b.x, b.y, b.width];
        })
      );
      ok(
        boxes
          .slice(0, 6)
          .every(
            (b) => Math.abs(b[1] - boxes[0][1]) <= 2 && Math.abs(b[2] - boxes[0][2]) <= 2
          ) &&
          boxes[6][1] > boxes[0][1] + 2 &&
          Math.abs(boxes[6][0] - boxes[0][0]) <= 2,
        'six equal columns and second row'
      );
      await l(s('A2')).focus();
      await press(s('A2'), 'ArrowRight');
      ok(await focused(s('A4')), 'skip blocked column');
      await press(s('A4'), 'ArrowDown');
      ok(await focused(s('B4')), 'vertical move');
      await press(s('B4'), 'ArrowDown');
      ok(await focused(s('B4')), 'row boundary');
      await click(s('A2'));
      ok(await l('#book').isDisabled(), 'anchor alone cannot book');
      await click(s('A5'));
      eq(await picks(), [], 'no partial hold across barrier');
      eq(await txt('#status'), 'разрыв', 'barrier notice');
      await click(s('A4'));
      await click(s('B4'));
      eq(await picks(), [], 'reject cross-row pair');
      await click(s('B6'));
      await press(s('B4'), 'Enter');
      eq(await picks(), ['B4', 'B5', 'B6'], 'reverse interval inclusive');
      await click('#book');
      ok(await focused(s('A1')), 'recover on free seat');
      eq(await attrs('#seats [tabindex="0"]', 'data-seat'), ['A1'], 'one keyboard stop');
      await click(s('A5'));
      await reload();
      eq(await picks(), [], 'draft not stored');
      ok(await l(s('B5')).isDisabled(), 'sale stored');
      await click(s('A1'));
      await click(s('A1'));
      await click('#book');
      ok(await focused(s('A2')), 'single sale recovers next free');

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
