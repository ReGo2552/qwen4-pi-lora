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

  eq(await t('#area'), '3.00', 'initial product');
  await pick('#unit', 'cm');
  eq(await v('#length'), '250', 'convert metres to cm');
  await fill('#length', '175.28');
  await fill('#width', '2');
  eq(await t('#area'), '3.51', 'cm edit changes canonical length');
  await pick('#unit', 'm');
  eq(await v('#length'), '1.753', 'rounded display');
  await pick('#unit', 'cm');
  eq(await v('#length'), '175.28', 'stored precision survives round trip');
  await fill('#length', '');
  await pick('#unit', 'm');
  eq(await v('#length'), '', 'empty stays empty');
  eq(await t('#area'), '', 'blank total');
}
