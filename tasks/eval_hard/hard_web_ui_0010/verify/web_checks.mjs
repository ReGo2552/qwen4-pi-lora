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
      ok((await l('#lines [data-code]').count()) === 4, 'allocation rows mounted');
      const inp = (k) => '[data-code="' + k + '"] input',
        share = (k) => '[data-code="' + k + '"] [data-share]';
      await layout();
      const amounts = () =>
        Promise.all(['oak', 'ash', 'elm', 'yew'].map((k) => txt(share(k))));
      eq(await amounts(), ['4', '2', '1', '0'], 'initial remainder distribution');
      for (const [k, n] of [
        ['oak', '1'],
        ['ash', '1'],
        ['elm', '1'],
        ['yew', '6']
      ])
        await fill(inp(k), n);
      await fill('#budget', '5');
      await click('#apply');
      eq(await amounts(), ['1', '1', '0', '3'], 'tied remainder by registration');
      await fill(inp('ash'), '7');
      await click('#sort');
      eq(
        await attrs('#lines [data-code]', 'data-code'),
        ['yew', 'oak', 'ash', 'elm'],
        'sort committed shares'
      );
      eq(await val(inp('ash')), '7', 'edited input follows identity');
      await fill(inp('oak'), '');
      await click('#apply');
      eq(await txt('#status'), 'invalid', 'blank rejected');
      eq(await amounts(), ['1', '1', '0', '3'], 'invalid leaves shares unchanged');
      eq(await txt('#allocated'), '5', 'sum remains committed');
      eq(await val(inp('ash')), '7', 'failed transaction preserves other drafts');
      await click('#discard');
      eq(await val(inp('ash')), '1', 'discard restores committed weight');
      for (const k of ['yew', 'oak', 'ash', 'elm']) await fill(inp(k), '0');
      await click('#apply');
      eq(await txt('#status'), 'invalid', 'no positive weights');
      await fill('#budget', '0');
      await click('#apply');
      eq(await amounts(), ['0', '0', '0', '0'], 'zero denominator valid for zero budget');
      await fill(inp('elm'), '4');
      await reload();
      eq(
        await attrs('#lines [data-code]', 'data-code'),
        ['oak', 'ash', 'elm', 'yew'],
        'reload default order'
      );
      eq(await val(inp('elm')), '0', 'unfinished draft lost');
      eq(await val('#budget'), '0', 'zero pool persisted');
      for (const k of ['oak', 'ash', 'elm', 'yew'])
        ok(
          await l(inp(k)).evaluate(
            (e) =>
              e.labels.length > 0 ||
              !!e.getAttribute('aria-label') ||
              !!e.getAttribute('aria-labelledby')
          ),
          'weight input named ' + k
        );

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
