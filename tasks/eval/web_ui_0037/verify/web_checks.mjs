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

  const add = async (str, keyName) => {
    await fill('#entry', str);
    await key('#entry', keyName);
  };
  await add(' Blue  Paper ', 'Enter');
  await add('BLUE PAPER', ',');
  await add('Tape', ',');
  eq(await texts('#tags li span'), 'Blue Paper|Tape', 'normalize duplicates');
  eq(await v('#entry'), '', 'clears editor');
  await fill('#entry', 'abc');
  await key('#entry', 'Backspace');
  eq(await v('#entry'), 'ab', 'Backspace edits nonempty input');
  eq(await t('#length'), '2', 'keeps chips while editing');
  await fill('#entry', '');
  await key('#entry', 'Backspace');
  eq(await texts('#tags li span'), 'Blue Paper', 'empty Backspace removes last');
  await add('Clips', 'Enter');
  await p('#tags li button').first().click();
  eq(await texts('#tags li span'), 'Clips', 'remove targeted label');
}
