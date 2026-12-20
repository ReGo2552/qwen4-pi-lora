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

  const ranks = () => texts('#scores tbody tr td:first-child'),
    names = () => texts('#scores tbody tr td:nth-child(2)');
  eq(await ranks(), '1|1|3|4', 'competition rank skips tied slots');
  eq(await names(), 'Mai|Noor|Rita|Arun', 'stable registration order');
  await pick('#entrant', 'a');
  await fill('#points', '12');
  await click('#save');
  eq(await ranks(), '1|1|1|4', 'adding a tie shifts following rank');
  await pick('#entrant', 'm');
  await fill('#points', '0');
  await click('#save');
  eq(await names(), 'Noor|Arun|Rita|Mai', 'zero score accepted');
  eq(await ranks(), '1|1|3|4', 'recompute after moving tie');
  await fill('#points', '');
  await click('#save');
  eq(
    await texts('#scores tbody tr td:last-child'),
    '12|12|8|0',
    'blank does not replace score'
  );
}
