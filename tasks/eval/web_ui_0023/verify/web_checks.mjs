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

  const near = (x, y) => Math.abs(x - y) < 3;
  ok(
    (await p('#nav').isVisible()) && !(await p('#toggle').isVisible()),
    'desktop nav always visible'
  );
  let n = await box('#nav'),
    a = await box('#article');
  ok(near(n.y, a.y) && n.x + n.width <= a.x + 1, 'desktop columns');
  await page.setViewportSize({ width: 390, height: 844 });
  await p('#toggle').waitFor({ state: 'visible' });
  ok(!(await p('#nav').isVisible()), 'starts collapsed');
  await click('#toggle');
  eq(await p('#toggle').getAttribute('aria-expanded'), 'true', 'accurate open state');
  n = await box('#nav');
  a = await box('#article');
  ok(n.y + n.height <= a.y + 1, 'mobile navigation above text');
  await click('#nav [data-entry=garden]');
  eq(await t('#heading'), 'Сад', 'selects article');
  ok(!(await p('#nav').isVisible()), 'selection collapses menu');
  await page.setViewportSize({ width: 1280, height: 800 });
  await p('#toggle').waitFor({ state: 'hidden' });
  ok(await p('#nav').isVisible(), 'desktop restored after narrow close');
  await page.setViewportSize({ width: 390, height: 844 });
  await p('#toggle').waitFor({ state: 'visible' });
  eq(
    await p('#toggle').getAttribute('aria-expanded'),
    'false',
    'new narrow entry starts closed'
  );
}
