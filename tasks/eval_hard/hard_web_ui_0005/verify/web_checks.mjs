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
      const parts = () =>
        l('#line span[data-tags]').evaluateAll((xs) =>
          xs.map((e) => [e.textContent, e.dataset.tags])
        );
      const add = async (k, a, b) => {
        await l('#label').selectOption(k);
        await fill('#start', a);
        await fill('#end', b);
        await click('#paint');
      };
      eq(await parts(), [['blue oak sings', '']], 'unchanged text in one run');
      await add('voice', '0', '4');
      await add('tone', '3', '8');
      eq(
        await parts(),
        [
          ['blu', 'voice'],
          ['e', 'tone voice'],
          [' oak', 'tone'],
          [' sings', '']
        ],
        'sorted overlap and exact half-open boundaries'
      );
      await add('beat', '8', '9');
      eq(
        await attrs('#layers button', 'data-label'),
        ['voice', 'tone', 'beat'],
        'fixture order not alpha'
      );
      eq(
        (await parts()).map((x) => x[1]),
        ['voice', 'tone voice', 'tone', 'beat', ''],
        'touching is not overlap'
      );
      await add('voice', '1.5', '7');
      eq(await txt('#notice'), 'range', 'fraction rejected');
      await reload();
      eq(await val('#start'), '0', 'invalid draft never stored');
      await click('#layers [data-label=tone]');
      ok(await focused('#start'), 'jump to editing start');
      eq(await val('#end'), '8', 'recall endpoints');
      await add('tone', '1', '3');
      eq(await txt('#notice'), '', 'successful edit clears notice');
      eq(
        (await parts()).slice(0, 4),
        [
          ['b', 'voice'],
          ['lu', 'tone voice'],
          ['e', 'voice'],
          [' oak', '']
        ],
        'replace label not append'
      );
      await click('#erase');
      eq(await val('#start'), '', 'cleared absent interval');
      ok(await l('#erase').isDisabled(), 'no erase for absent');
      await add('voice', '', '4');
      eq(await txt('#notice'), 'range', 'blank not zero');
      await reload();
      eq(
        await txt('#line'),
        'blue oak sings',
        'original transcript unchanged after reload'
      );

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
