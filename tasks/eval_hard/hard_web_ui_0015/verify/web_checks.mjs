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
      ok(
        (await l('#conflicts [data-key]').count()) === 6,
        'three actual conflicts render side controls'
      );
      await layout();
      const pick = (k, s) => '#conflicts [data-key="' + k + '"][data-side="' + s + '"]',
        ids = (zone) => attrs(zone + ' [data-id]', 'data-id'),
        field = (zone, k, f) =>
          txt(zone + ' [data-id="' + k + '"] [data-field="' + f + '"]');
      eq(await txt('#remaining'), '3', 'only true conflicts');
      eq(
        await ids('#preview'),
        ['lamp', 'tray', 'card', 'dye'],
        'unresolved insertion absent and unchanged delete auto'
      );
      eq(
        await field('#preview', 'lamp', 'title'),
        'Reading lamp',
        'independent left field'
      );
      eq(await field('#preview', 'lamp', 'color'), 'amber', 'independent right field');
      eq(await field('#preview', 'tray', 'title'), 'Tray', 'conflict base preview');
      eq(await field('#preview', 'tray', 'color'), 'rust', 'agreed edit kept');
      eq(await field('#preview', 'card', 'color'), 'gray', 'atomic record fallback');
      ok(await l('#publish').isDisabled(), 'cannot publish unresolved');
      await click(pick('new.record', 'left'));
      await click(pick('card.record', 'left'));
      eq(
        await ids('#preview'),
        ['lamp', 'tray', 'dye', 'new'],
        'delete choice removes row immediately'
      );
      await click(pick('tray.title', 'right'));
      eq(await txt('#remaining'), '0', 'resolved counter');
      await click(pick('new.record', 'right'));
      eq(
        await attr(pick('new.record', 'left'), 'aria-pressed'),
        'false',
        'switch replaces prior selection'
      );
      eq(
        await field('#preview', 'new', 'color'),
        'aqua',
        'replace whole inserted record'
      );
      await click('#publish');
      eq(await ids('#published'), ['lamp', 'tray', 'dye', 'new'], 'snapshot published');
      await click(pick('card.record', 'right'));
      eq(await field('#preview', 'card', 'color'), 'blue', 'edit alternative');
      eq(await ids('#published'), ['lamp', 'tray', 'dye', 'new'], 'published isolated');
      await click('#clear');
      eq(await txt('#remaining'), '3', 'clear resets all choices');
      eq(
        await field('#published', 'tray', 'title'),
        'Wide tray',
        'clear preserves proof'
      );
      await click(pick('tray.title', 'left'));
      await reload();
      eq(await txt('#remaining'), '3', 'reload discards in-progress choices');
      eq(await field('#published', 'new', 'color'), 'aqua', 'reload retains published');
      for (const [key, side] of [
        ['tray', 'left'],
        ['card', 'right'],
        ['new', 'right']
      ]) {
        const name = new RegExp('(?=.*' + key + ')(?=.*' + side + ')', 'i');
        ok(
          (await page.getByRole('button', { name }).count()) >= 1,
          'conflict accessible name: ' + key + ' ' + side
        );
      }

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
