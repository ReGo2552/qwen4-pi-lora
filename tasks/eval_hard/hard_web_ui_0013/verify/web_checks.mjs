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
      ok((await l('#pixels button[data-cell]').count()) === 16, 'pixel editor mounted');
      const at = (r, c) => '[data-cell="' + r + ',' + c + '"]',
        grid = async () => {
          const v = await attrs('#pixels button', 'data-value');
          return [0, 4, 8, 12].map((i) => v.slice(i, i + 4).join(''));
        };
      await layout();
      const boxes = await l('#pixels button').evaluateAll((ns) =>
        ns.map((n) => {
          const b = n.getBoundingClientRect();
          return [b.x, b.y, b.width, b.height];
        })
      );
      ok(
        boxes.every(
          (b) => Math.abs(b[2] - b[3]) <= 2 && Math.abs(b[2] - boxes[0][2]) <= 2
        ) &&
          Math.abs(boxes[3][1] - boxes[0][1]) <= 2 &&
          boxes[4][1] > boxes[0][1] + 2 &&
          Math.abs(boxes[4][0] - boxes[0][0]) < 2,
        'equal squares in four columns'
      );
      await l('#mode').selectOption('fill');
      await click(at(0, 0));
      eq(await grid(), ['o..X', '.XX.', '.XX.', 'X..X'], 'diagonal does not join fill');
      await click('#undo');
      await l('#ink').selectOption('X');
      await click(at(0, 0));
      ok(!(await l('#redo').isDisabled()), 'unchanged fill preserves redo');
      await click('#redo');
      await l('#ink').selectOption('.');
      await l('#mirror').check();
      await click(at(0, 0));
      eq(
        await grid(),
        ['....', '.XX.', '.XX.', 'X..X'],
        'mirror recolors different underlying color'
      );
      await click('#undo');
      eq((await grid())[0], 'o..X', 'mirror stroke undone atomically');
      await l('#ink').selectOption('o');
      await click(at(1, 1));
      eq(await grid(), ['o..X', '.oo.', '.oo.', 'X..X'], 'connected component recolored');
      ok(await l('#redo').isDisabled(), 'branch truncated');
      await press(at(1, 1), 'ArrowLeft');
      ok(await focused(at(1, 0)), 'arrow navigation');
      await press(at(1, 0), 'ArrowLeft');
      ok(await focused(at(1, 0)), 'stop at left edge');
      await l('#mirror').uncheck();
      await l('#mode').selectOption('pen');
      await press(at(1, 0), 'Space');
      eq(await attr(at(1, 0), 'data-value'), 'o', 'keyboard paints');
      await reload();
      eq(await attr(at(1, 0), 'data-value'), 'o', 'picture persisted');
      eq(
        await attrs('#pixels [tabindex="0"]', 'data-cell'),
        ['0,0'],
        'editing focus reset'
      );
      eq(await val('#mode'), 'pen', 'tool reset');
      ok(
        !(await l('#mirror').isChecked()) && (await l('#undo').isDisabled()),
        'mirror/history reset'
      );

      await layout();
    } catch (e) {
      failures.push(width + ': ' + String(e));
    }
  }
  if (failures.length) throw Error(failures.join('; '));
}
