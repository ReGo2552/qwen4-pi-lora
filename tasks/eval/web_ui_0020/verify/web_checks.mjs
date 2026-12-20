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

  eq(
    await texts('#show tbody tr td.time'),
    '23:40|23:55|00:05 (+1)',
    'row labels across midnight'
  );
  eq(await t('#finish'), '00:35 (+1)', 'initial finish');
  await p('#show tbody input[type=number]').nth(1).fill('');
  eq(await t('#finish'), '00:25 (+1)', 'empty becomes zero');
  await fill('#start', '08:05');
  eq(await texts('#show tbody tr td.time'), '08:05|08:20|08:20', 'all starts respond');
  await p('#show tbody input').nth(0).fill('2890');
  eq(await t('#finish'), '08:45 (+2)', 'counts two elapsed days');
}
