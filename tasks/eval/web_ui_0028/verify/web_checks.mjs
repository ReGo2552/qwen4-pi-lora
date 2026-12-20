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
    p('#trail').evaluate((x) => [
      x.scrollWidth,
      x.clientWidth,
      getComputedStyle(x).textOverflow,
      getComputedStyle(x).whiteSpace
    ]);
  let m = await metrics();
  ok(m[0] <= m[1] + 1, 'desktop trail is legible');
  await page.setViewportSize({ width: 390, height: 844 });
  m = await metrics();
  ok(
    m[0] > m[1] + 10 && m[2] === 'ellipsis' && m[3] === 'nowrap',
    'only middle path elides on mobile'
  );
  let up = await box('#up'),
    leaf = await box('#leaf');
  ok(
    up.x >= 0 &&
      leaf.x + leaf.width <= 391 &&
      Math.abs(up.y + up.height / 2 - (leaf.y + leaf.height / 2)) < 4,
    'ends remain intact in same row'
  );
  ok((await t('#trail')).includes('Материалы весеннего выпуска'), 'DOM path kept');
  await click('#up');
  eq(await t('#leaf'), 'Фотографии', 'navigate one level');
  for (let i = 0; i < 3; i++) await click('#up');
  eq(await t('#leaf'), 'Архив', 'root name');
  ok(await p('#up').isDisabled(), 'root has no parent');
}
