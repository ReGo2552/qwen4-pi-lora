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

  eq(await t('#period'), '2024-01-31', 'anchor date');
  await click('#next');
  eq(await t('#period'), '2024-02-29', 'leap February');
  await click('#next');
  eq(await t('#period'), '2024-03-31', 'anchor restored after short month');
  await fill('#anchor', '2025-01-30');
  await click('#previous');
  eq(await t('#period'), '2024-12-30', 'cross year');
  await click('#next');
  await click('#next');
  eq(await t('#period'), '2025-02-28', 'ordinary February');
  await click('#previous');
  eq(await t('#period'), '2025-01-30', 'new anchor remembered');
}
