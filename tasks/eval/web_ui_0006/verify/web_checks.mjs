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

  await click('#edit');
  await fill('#draft', 'Черновик');
  eq(await t('#caption'), 'Утренняя смена', 'draft does not change published title');
  await click('#cancel');
  await click('#edit');
  eq(await v('#draft'), 'Утренняя смена', 'cancel discards draft');
  await fill('#draft', '   ');
  await click('#commit');
  ok(await p('#editor').isVisible(), 'empty stays open');
  await fill('#draft', ' Вечерняя ');
  await click('#commit');
  eq(await t('#caption'), 'Вечерняя', 'commits trimmed title');
  await click('#edit');
  await fill('#draft', 'Другое');
  await key('#draft', 'Escape');
  eq(await page.evaluate(() => document.activeElement.id), 'edit', 'focus returns');
  await click('#edit');
  eq(await v('#draft'), 'Вечерняя', 'Escape discards edits');
}
