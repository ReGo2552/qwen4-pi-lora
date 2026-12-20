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
        (await l('#candidates [data-candidate]').count()) === 4,
        'participation controls mounted'
      );
      await layout();
      const c = (k) => '[data-candidate="' + k + '"]',
        counts = () => l('#counts [data-votes]').allTextContents();
      eq(await txt('#round'), '1', 'first round');
      ok(await l('#prev').isDisabled(), 'first boundary');
      eq(
        await counts(),
        ['2', '1', '1', '2'],
        'first preference includes unknown/repeat ballot just once'
      );
      eq(await txt('#event'), 'out:C', 'latest loses lowest tie');
      eq(await txt('#exhausted'), '1', 'empty ballot');
      await click('#next');
      eq(
        await attrs('#counts [data-id]', 'data-id'),
        ['A', 'B', 'D'],
        'removed first loser'
      );
      eq(await counts(), ['2', '2', '2'], 'three-way tie after transfer');
      eq(await txt('#event'), 'out:D', 'late registration loses tie');
      await click('#next');
      eq(await txt('#exhausted'), '2', 'no active preference noted');
      eq(await counts(), ['2', '3'], 'transfer from D');
      eq(await txt('#event'), 'win:B', 'majority of live ballots only');
      ok(await l('#next').isDisabled(), 'terminal boundary');
      eq(await attr('#event', 'aria-live'), 'polite', 'accessible update');
      await click('#prev');
      await click(c('B'));
      eq(await txt('#round'), '1', 'configuration resets to round one');
      eq(await attr(c('B'), 'aria-pressed'), 'false', 'initial roster withdrawal');
      eq(await counts(), ['2', '2', '2'], 'from scratch without B');
      await click('#next');
      await reload();
      eq(await txt('#round'), '1', 'round cursor not persisted');
      eq(await attr(c('B'), 'aria-pressed'), 'false', 'withdrawal persists');
      await click(c('A'));
      await click(c('D'));
      ok(await l(c('C')).isDisabled(), 'cannot withdraw sole candidate');
      eq(await txt('#event'), 'win:C', 'last candidate wins');
      await click(c('B'));
      ok(!(await l(c('C')).isDisabled()), 'restore another participant');

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
