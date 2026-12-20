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

  const pageButton = (n) => p('#pages button[data-page="' + n + '"]');
  await pageButton(8).click({ modifiers: ['Shift'] });
  eq(await t('#selected'), '8', 'no previous anchor');
  await pageButton(6).click();
  await pageButton(3).click({ modifiers: ['Shift'] });
  eq(await t('#selected'), '3,4,5,6,8', 'backwards inclusive range preserves outside');
  eq(await pageButton(4).getAttribute('aria-pressed'), 'true', 'button state updated');
  await pageButton(4).click({ modifiers: ['Shift'] });
  eq(await t('#selected'), '3,8', 'range deselection with fixed anchor');
}
