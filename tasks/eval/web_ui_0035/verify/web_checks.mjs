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

  await fill('#search', 'CLOUD');
  eq(await texts('#books li span'), 'Cloud Atlas|Cloud Watch', 'visible subset');
  await click('#mark');
  eq(await t('#done'), '2', 'bulk affects only visible IDs');
  await click('#mark');
  eq(await t('#done'), '2', 'bulk action idempotent');
  await fill('#search', '');
  await p('#pending').check();
  eq(
    await texts('#books li span'),
    'River Map|Stone',
    'hidden titles had not been marked'
  );
  await p('#books li input').first().click();
  eq(await texts('#books li span'), 'Stone', 'manual mark updates pending filter');
  await fill('#search', 'not in catalog');
  await click('#mark');
  eq(await t('#done'), '3', 'empty subset leaves global count alone');
}
