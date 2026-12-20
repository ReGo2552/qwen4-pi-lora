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

  const status = () => texts('#ledger tbody tr td:nth-child(2)');
  eq(await status(), 'активен|активен|ожидается', 'end date and one-day pass are active');
  eq(await t('#active'), '2', 'exact boundary count');
  await fill('#asof', '2025-03-11');
  eq(await status(), 'закрыт|закрыт|ожидается', 'day after expiry');
  await fill('#asof', '2025-04-01');
  eq(await t('#active'), '1', 'opening date inclusive');
  eq(
    await texts('#ledger tbody tr td:first-child'),
    'Март|Субботник|Апрель',
    'stable row order'
  );
}
