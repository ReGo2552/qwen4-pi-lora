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

  await click('#split');
  eq(await texts('#shares li'), '334|333|333', 'one extra cent kept');
  await fill('#total', '0,05');
  await fill('#people', '3');
  await click('#split');
  eq(await texts('#shares li'), '2|2|1', 'two-cent remainder');
  await fill('#total', '1.999');
  await click('#split');
  eq(await p('#shares li').count(), 0, 'invalid rows cleared');
  ok((await t('#error')).length > 0, 'invalid feedback');
  await fill('#total', '0');
  await click('#split');
  eq(await texts('#shares li'), '0|0|0', 'zero is valid');
  eq(await t('#error'), '', 'feedback cleared');
}
