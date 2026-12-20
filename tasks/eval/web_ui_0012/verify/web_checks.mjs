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

  const apply = async (v) => {
    await fill('#color', v);
    await click('#apply');
  };
  ok(await p('#undo').isDisabled(), 'start boundary');
  await apply('#113355');
  await apply('#557799');
  await click('#undo');
  eq(await t('#current'), '#113355', 'undo to middle');
  await click('#redo');
  eq(await t('#current'), '#557799', 'redo to tip');
  await click('#undo');
  await apply('#335577');
  ok(await p('#redo').isDisabled(), 'discard old future after fork');
  await apply('#335577');
  await click('#undo');
  eq(await t('#current'), '#113355', 'no duplicate after applying same color');
}
