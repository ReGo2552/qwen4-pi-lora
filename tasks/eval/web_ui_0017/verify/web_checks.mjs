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

  const names = () => texts('#queue li span');
  const row = (name) =>
    p('#queue li').filter({ has: page.getByText(name, { exact: true }) });
  ok(
    await p('#queue li').first().locator('[data-step="-1"]').isDisabled(),
    'first cannot rise'
  );
  await row('Двор').locator('[data-step="1"]').click();
  eq(await names(), 'Вода|Лес|Двор|Камни', 'move one row');
  eq(
    await page.evaluate(
      () => document.activeElement?.closest('li')?.querySelector('span')?.textContent
    ),
    'Двор',
    'focus stays on moved reading'
  );
  await row('Двор').locator('[data-step="1"]').click();
  eq(await names(), 'Вода|Лес|Камни|Двор', 'second click targets moved row');
  ok(await row('Двор').locator('[data-step="1"]').isDisabled(), 'last cannot descend');
}
