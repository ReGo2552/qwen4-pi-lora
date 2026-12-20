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

  await fill('#query', ' LaMp ');
  eq(await texts('#rows li'), 'Lamp repair|Lamp invoice', 'case and outer spaces');
  await pick('#state', 'closed');
  eq(await texts('#rows li'), 'Lamp invoice', 'combined constraints');
  eq(await t('#count'), '1', 'result count');
  await fill('#query', '');
  eq(
    await texts('#rows li'),
    'Lamp invoice|Badge issue',
    'clearing one filter preserves the other'
  );
  await fill('#query', 'zz');
  eq(await t('#count'), '0', 'empty result');
}
