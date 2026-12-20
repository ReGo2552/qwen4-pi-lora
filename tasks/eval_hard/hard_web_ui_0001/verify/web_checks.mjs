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
      const row = (k) => '#changes [data-key="' + k + '"]';
      eq(
        await attrs('#changes [data-key]', 'data-key'),
        ['fern', 'iris', 'mint', 'moss', 'reed'],
        'sorted union'
      );
      eq(
        await attrs('#changes [data-key]', 'data-kind'),
        ['same', 'edit', 'same', 'add', 'drop'],
        'zero and absence differ'
      );
      ok(await l('#review').isDisabled(), 'no inherited selection');
      await click(row('moss'));
      eq(await txt('#detail'), 'moss: ∅ → 0', 'new zero detail');
      await click('#review');
      eq(await attr(row('moss'), 'aria-pressed'), 'true', 'review present');
      ok(await focused(row('moss')), 'focus returns');
      await l('#diff').check();
      eq(
        await attrs('#changes [data-key]', 'data-key'),
        ['iris', 'moss', 'reed'],
        'diff filter'
      );
      eq(await txt('#detail'), 'moss: ∅ → 0', 'visible current survives filtering');
      await l('#left').selectOption('B');
      await l('#right').selectOption('A');
      eq(await attr(row('moss'), 'aria-pressed'), 'false', 'directional review');
      ok(await l('#review').isDisabled(), 'switch clears current');
      await click(row('reed'));
      eq(await txt('#detail'), 'reed: ∅ → 2', 'reverse addition');
      await reload();
      eq(await attr(row('moss'), 'aria-pressed'), 'true', 'pair survives reload');
      await click(row('fern'));
      await l('#diff').check();
      eq(await txt('#detail'), '', 'hidden current loses detail');
      ok(await l('#review').isDisabled(), 'cannot review hidden');
      await l('#right').selectOption('C');
      eq(
        await attrs('#changes [data-key]', 'data-key'),
        ['fern', 'mint', 'moss'],
        'third version has independent diff'
      );

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
