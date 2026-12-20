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

  await key('#am', 'ArrowLeft');
  eq(await page.evaluate(() => document.activeElement.id), 'pm', 'Left wraps');
  eq(await p('[role=tab][aria-selected=true]').count(), 1, 'one selected');
  eq(await p('[role=tabpanel]:visible').getAttribute('id'), 'c', 'matching panel only');
  await key('#pm', 'ArrowRight');
  eq(await p('[role=tab][tabindex="0"]').getAttribute('id'), 'am', 'right wraps');
  await key('#am', 'End');
  await key('#pm', 'Home');
  eq(
    await page.evaluate(() => document.activeElement.id),
    'am',
    'Home and End move focus'
  );
  await click('#noon');
  eq(await p('[role=tabpanel]:visible').getAttribute('id'), 'b', 'pointer activates');
}
