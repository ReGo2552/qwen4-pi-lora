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

  for (const w of [1280, 390]) {
    await page.setViewportSize({ width: w, height: 800 });
    await pick('#kind', '');
    const scrollY = await page.evaluate(() => window.scrollY);
    await p('#window').evaluate((x) => {
      x.scrollTop = 180;
    });
    ok(await p('#window').evaluate((x) => x.scrollTop >= 150), 'list scrolls');
    const frame = await box('#window'),
      bar = await box('#bar');
    ok(Math.abs(frame.y - bar.y) <= 3, 'bar stays at top of its scroll frame');
    eq(await page.evaluate(() => window.scrollY), scrollY, 'outer page did not move');
    await pick('#kind', 'eve');
    eq(await t('#shown'), '21', 'filtered count');
    eq(await p('#window').evaluate((x) => x.scrollTop), 0, 'filter resets list scroll');
    eq(await p('#entries li').first().innerText(), 'Вечер 2', 'filtered records');
  }
}
