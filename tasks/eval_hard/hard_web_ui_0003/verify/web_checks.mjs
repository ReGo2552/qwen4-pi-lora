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
      const row = (id) => '[data-track="' + id + '"] ',
        op = (id, v) => row(id) + '[data-do="' + v + '"]';
      eq(await txt('#total'), '237', 'initial output sum');
      ok(await l('#recall').isDisabled(), 'no snapshot yet');
      await click(op('cello', 'solo'));
      eq(await txt('#total'), '55', 'solo isolates');
      await click(op('cello', 'mute'));
      eq(await txt('#total'), '0', 'muted solo still isolates');
      await click(op('flute', 'solo'));
      eq(await txt('#total'), '70', 'two solos plus mute');
      await click('[data-bus=north]');
      eq(await txt('#total'), '0', 'bus dominates solo');
      await click('#store');
      await click('[data-bus=north]');
      await fill(row('flute') + 'input', '86.8');
      await press(row('flute') + 'input', 'Enter');
      eq(await txt('#total'), '86', 'integer floor');
      await reload();
      eq(await val(row('flute') + 'input'), '86', 'live gain stored');
      await click('#recall');
      eq(await txt('#total'), '0', 'snapshot restores bus');
      eq(
        await attr(op('cello', 'mute'), 'aria-pressed'),
        'true',
        'snapshot restores personal mute'
      );
      eq(await val(row('flute') + 'input'), '70', 'snapshot independent of edits');
      await click('[data-bus=north]');
      await click('#recall');
      eq(await attr('[data-bus=north]', 'aria-pressed'), 'true', 'repeatable recall');
      await click('[data-bus=north]');
      await fill(row('flute') + 'input', '');
      await press(row('flute') + 'input', 'Enter');
      eq(await val(row('flute') + 'input'), '70', 'empty retains level');

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
