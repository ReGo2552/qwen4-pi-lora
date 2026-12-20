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

  await click('#next');
  await click('#next');
  eq(await t('#page'), '3/4', 'can turn pages');
  await fill('#query', 'B');
  eq(await texts('#items li'), 'Bee|Birch', 'resets page after search');
  eq(await t('#page'), '1/1', 'new count');
  ok(
    (await p('#next').isDisabled()) && (await p('#prev').isDisabled()),
    'single-page controls'
  );
  await fill('#query', 'z');
  eq(await t('#page'), '0/0', 'empty page');
}
