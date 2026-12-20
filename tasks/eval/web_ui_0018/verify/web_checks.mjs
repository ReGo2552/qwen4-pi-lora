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

  const mixed = () => p('#all').evaluate((e) => e.indeterminate);
  ok(await mixed(), 'initial partial state');
  await click('#all');
  ok(await p('#all').isChecked(), 'bulk check covers all');
  eq(await t('#preview'), 'Автор · Год · Тема · Серия', 'preview in form order');
  await p('#fields input').nth(1).uncheck();
  ok(await mixed(), 'removing one restores partial');
  await click('#all');
  await click('#all');
  eq(await t('#preview'), '—', 'empty preview');
  ok(
    !(await mixed()) && !(await p('#all').isChecked()),
    'empty parent neither checked nor mixed'
  );
}
