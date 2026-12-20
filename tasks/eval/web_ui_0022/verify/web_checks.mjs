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

  const metrics = () =>
    p('#frame').evaluate((x) => [
      x.scrollWidth,
      x.clientWidth,
      getComputedStyle(x).overflowX
    ]);
  let [sw, cw] = await metrics();
  ok(sw <= cw + 1, 'all columns fit desktop');
  await page.setViewportSize({ width: 390, height: 844 });
  let m = await metrics();
  ok(
    m[0] > m[1] + 24 && ['auto', 'scroll'].includes(m[2]),
    'narrow table is its own horizontal scroll container'
  );
  await p('#frame').evaluate((x) => {
    x.scrollLeft = x.scrollWidth;
  });
  let cell = await box('#receipts tbody tr:first-child td:last-child'),
    frame = await box('#frame');
  ok(
    cell.x >= frame.x - 1 && cell.x + cell.width <= frame.x + frame.width + 1,
    'last cell reachable'
  );
  ok(
    await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1),
    'page does not expand'
  );
  await pick('#period', '06');
  eq(
    await texts('#receipts tbody tr td:first-child'),
    'R21|R22',
    'filter works after scrolling'
  );
}
