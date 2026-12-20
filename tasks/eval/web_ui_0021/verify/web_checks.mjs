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

  const cards = () =>
    p('#gallery article').evaluateAll((nodes) =>
      nodes.map((n) => {
        const r = n.getBoundingClientRect();
        return [r.left, r.top, r.right, r.bottom];
      })
    );
  let a = await cards();
  eq(a.length, 6, 'all six cards');
  ok(
    Math.abs(a[0][1] - a[2][1]) < 2 &&
      a[0][2] < a[1][0] &&
      a[1][2] < a[2][0] &&
      a[3][1] > a[0][3],
    'three columns with row gap at desktop'
  );
  await page.setViewportSize({ width: 390, height: 844 });
  a = await cards();
  ok(
    a.every((b, i) => b[0] >= 0 && b[2] <= 391 && (!i || b[1] > a[i - 1][3])),
    'one column with gap on narrow screen'
  );
  await pick('#series', 'stone');
  eq(await texts('#gallery article h2'), 'Порода|Мрамор|Кварц', 'filter keeps DOM order');
  await page.setViewportSize({ width: 1280, height: 800 });
  a = await cards();
  ok(
    a.length === 3 && a.every((b) => Math.abs(b[1] - a[0][1]) < 2),
    'filtered selection fills first row'
  );
}
