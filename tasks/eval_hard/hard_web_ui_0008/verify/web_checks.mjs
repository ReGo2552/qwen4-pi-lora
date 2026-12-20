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
      const row = (k) => '[data-node="' + k + '"] ',
        set = (k, v) => l(row(k) + 'select').selectOption(v);
      eq(await txt(row('lab') + '[data-origin]'), 'default', 'root fallback');
      await set('north', 'off');
      eq(
        await txt(row('lab') + '[data-origin]'),
        'north',
        'explicit off propagates its identity'
      );
      eq(await txt('#dirty'), '1', 'one override');
      eq(await txt('#impact'), '0', 'origin alone does not count');
      await click('#apply');
      await set('studio', 'on');
      eq(await txt('#impact'), '3', 'only unshielded subtree changes');
      eq(await txt(row('archive') + '[data-effective]'), 'off', 'shield off');
      await set('lab', 'on');
      eq(await txt('#dirty'), '2', 'dirty counts explicit toggles not descendants');
      eq(await txt('#impact'), '4', 'leaf override contributes');
      await reload();
      eq(await val(row('north') + 'select'), 'off', 'saved off remains');
      eq(await val(row('lab') + 'select'), 'inherit', 'draft not committed');
      await set('studio', 'on');
      await click('#apply');
      await set('north', 'inherit');
      eq(await txt('#impact'), '3', 'removing mask reveals ancestor in whole subtree');
      await click('#cancel');
      eq(
        await txt(row('lab') + '[data-origin]'),
        'north',
        'cancel restores explicit mask'
      );
      ok(
        (await l('#apply').isDisabled()) && (await l('#cancel').isDisabled()),
        'clean controls disabled'
      );

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
