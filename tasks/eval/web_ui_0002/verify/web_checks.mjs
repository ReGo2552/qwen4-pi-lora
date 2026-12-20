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

  await click('#sort');
  eq(await texts('#rows td:first-child'), 'Cotton|Jute|Linen|Silk', 'numeric ascending');
  eq(await p('#length').getAttribute('aria-sort'), 'ascending', 'ascending state');
  await click('#sort');
  eq(
    await texts('#rows td:first-child'),
    'Silk|Linen|Cotton|Jute',
    'descending with stable ties'
  );
  eq(await p('#length').getAttribute('aria-sort'), 'descending', 'descending state');
}
