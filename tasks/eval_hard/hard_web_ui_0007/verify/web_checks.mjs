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
      const row = (k) => '[data-cue="' + k + '"] ',
        inp = (k) => row(k) + 'input',
        set = async (k, v) => {
          await fill(inp(k), v);
          await press(inp(k), 'Enter');
        };
      eq(await txt(row('bell') + '[data-start]'), '09:24', 'anchor minute');
      eq(await txt('#slack'), '10', 'slack excludes compulsory gaps');
      await set('tune', '14');
      eq(await val(inp('tune')), '14', 'touching anchor allowed');
      eq(
        await txt(row('sound') + '[data-end]'),
        '09:22',
        'ripple ends before compulsory gap'
      );
      eq(await txt('#slack'), '4', 'one gap used');
      ok(await focused(inp('tune')), 'focus after redraw');
      await set('sound', '7');
      eq(await txt('#notice'), 'collision', 'anchor conflict rejected');
      eq(await val(inp('sound')), '6', 'revert conflicting duration');
      await set('hosts', '0');
      eq(await txt('#notice'), 'invalid', 'bad duration separate from collision');
      await click('#undo');
      eq(await val(inp('tune')), '8', 'one undo despite rejected edits');
      ok(await l('#undo').isDisabled(), 'no invalid history');
      await click('#redo');
      await click('#undo');
      await set('tune', '8');
      ok(!(await l('#redo').isDisabled()), 'no-op preserves redo');
      await set('hosts', '11');
      ok(await l('#redo').isDisabled(), 'new branch discards redo');
      eq(await txt(row('break') + '[data-start]'), '09:43', 'second anchor not shifted');
      await reload();
      eq(await val(inp('hosts')), '11', 'applied duration persisted');
      ok(
        (await l('#undo').isDisabled()) && (await l('#redo').isDisabled()),
        'history transient'
      );

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
