export async function run(page, { expect }) {
  const p = (s) => page.locator(s);
  const t = async (s) => (await p(s).innerText()).trim();
  const v = (s) => p(s).inputValue();
  const texts = async (s) =>
    (await p(s).allTextContents()).map((s) => s.trim()).join('|');
  const click = (s) => p(s).click();
  const fill = (s, val) => p(s).fill(val);
  const pick = (s, val) => p(s).selectOption(val);
  const key = (s, val) => p(s).press(val);
  const box = (s) => p(s).boundingBox();
  const eq = (actual, expected, why) => expect.equal(actual, expected, why);
  const ok = (cond, why) => expect.ok(cond, why);

  const verify = async (values) => {
    const shapes = await p('#plot article').evaluateAll((ns) =>
      ns.map((n) => {
        const a = n.querySelector('.track').getBoundingClientRect(),
          b = n.querySelector('.bar').getBoundingClientRect();
        return [a.left, a.width, b.left, b.width];
      })
    );
    eq(shapes.length, values.length, 'one bar per reading');
    const lim = Math.max(...values.map(Math.abs));
    shapes.forEach(([l, w, x, b], i) => {
      const span = ((w / 2) * Math.abs(values[i])) / lim;
      ok(
        Math.abs(b - span) <= 2 &&
          Math.abs(x - (l + w / 2 - (values[i] < 0 ? span : 0))) <= 2,
        'signed geometry ' + i
      );
    });
  };
  await verify([-8, 4, 0]);
  eq(await texts('#plot .reading'), 'A: -8|B: 4|C: 0', 'original labels');
  await pick('#period', 'late');
  await verify([3, -6, 12]);
  await page.setViewportSize({ width: 390, height: 844 });
  await verify([3, -6, 12]);
  eq(await texts('#plot .reading'), 'D: 3|E: -6|F: 12', 'new labels');
}
