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
      const choose = (id) => '#catalog [data-id="' + id + '"]',
        plan = () => attrs('#plan [data-unit]', 'data-unit');
      await click(choose('print'));
      eq(
        await plan(),
        ['base', 'lens', 'ink', 'print'],
        'diamond closure stable exactly once'
      );
      eq(await txt('#hours'), '7', 'deduplicated total');
      eq(await attr(choose('base'), 'aria-pressed'), 'false', 'implicit not explicit');
      await click(choose('ink'));
      ok(await focused(choose('ink')), 'refocus toggled control');
      eq(
        await attr('#plan [data-unit=ink]', 'data-source'),
        'explicit',
        'promote implicit'
      );
      await click(choose('frame'));
      eq(await txt('#status'), 'лимит', 'reject whole over-budget branch');
      eq(await plan(), ['base', 'lens', 'ink', 'print'], 'atomic chain rollback');
      await reload();
      eq(await attr(choose('frame'), 'aria-pressed'), 'false', 'rejection not persisted');
      eq(await attr(choose('ink'), 'aria-pressed'), 'true', 'promoted retained');
      await click(choose('print'));
      eq(await plan(), ['base', 'ink'], 'only last dependents released');
      await click(choose('frame'));
      eq(await plan(), ['base', 'lens', 'ink', 'frame'], 'independent goal union');
      eq(await txt('#hours'), '8', 'combined cost');
      eq(await txt('#status'), '', 'successful change clears error');
      await click(choose('show'));
      eq(await txt('#status'), 'лимит', 'transitive conflict');
      await click(choose('ink'));
      eq(await txt('#status'), '', 'error resets after same-session success');

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
