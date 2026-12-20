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
      ok((await l('[data-want]').count()) === 3, 'material queue mounted');
      const order = (k) => '[data-order="' + k + '"]',
        state = (k) => attr(order(k), 'data-state'),
        stock = (k) => txt('[data-item="' + k + '"]'),
        release = (k) => click(order(k) + ' [data-release]');
      await layout();
      async function add(name, items) {
        await fill('#name', name);
        for (const k of ['red', 'blue', 'lime'])
          await fill('[data-want="' + k + '"]', String(items[k] ?? ''));
        await click('#add');
      }
      await add(' Drawer ', { red: 2 });
      eq(await state('Drawer'), 'held', 'grant trimmed order');
      await add('Poster', { red: 1, blue: 2 });
      eq(await state('Poster'), 'waiting', 'atomic shortage');
      eq(await stock('blue'), '2', 'partial order consumes no units');
      await add('Ribbon', { blue: 1 });
      eq(
        await state('Ribbon'),
        'waiting',
        'free but senior claim blocks one-SKU newcomer'
      );
      await add('Lime', { lime: 1 });
      eq(await state('Lime'), 'held', 'disjoint can bypass');
      eq(await stock('lime'), '0', 'independent grant consumes');
      await add('Poster', { blue: 1 });
      eq(await txt('#notice'), 'invalid', 'duplicate rejected');
      eq(await val('#name'), 'Poster', 'failed form remains');
      await add('TooMuch', { blue: 3 });
      eq(await l('#requests [data-order]').count(), 4, 'over-cap not inserted');
      await reload();
      eq(
        await attrs('#requests [data-order]', 'data-order'),
        ['Drawer', 'Poster', 'Ribbon', 'Lime'],
        'order persisted'
      );
      eq(await val('#name'), '', 'draft not persisted');
      await release('Drawer');
      eq(await state('Poster'), 'held', 'oldest newly feasible promoted');
      eq(await state('Ribbon'), 'waiting', 'later still waits');
      eq(await stock('red'), '1', 'mixed allocation exact');
      await release('Poster');
      eq(await state('Ribbon'), 'held', 'next released');
      eq(await stock('blue'), '1', 'free blue reflects actual holdings');
      await add('Block', { red: 2, blue: 2 });
      await add('Tail', { red: 1 });
      eq(await state('Tail'), 'waiting', 'waiting blocks tail');
      await release('Block');
      eq(await state('Tail'), 'held', 'cancel waiting also reruns allocator');
      eq(await attr('#notice', 'aria-live'), 'polite', 'accessible feedback');

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
