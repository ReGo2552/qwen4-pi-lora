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

  eq(await t('#published'), 'Meeting opened.', 'initial minutes');
  await fill('#draft', 'Only a draft');
  await page.reload();
  eq(await v('#draft'), 'Only a draft', 'draft survives reload');
  eq(await t('#published'), 'Meeting opened.', 'draft never implicitly approved');
  await fill('#draft', '  Notes accepted  ');
  await click('#publish');
  await page.reload();
  eq(await t('#published'), 'Notes accepted', 'approved text saved trimmed');
  await fill('#draft', '  ');
  await click('#publish');
  eq(await t('#published'), 'Notes accepted', 'blank not promoted');
  await click('#discard');
  await page.reload();
  eq(await v('#draft'), 'Notes accepted', 'discard restores durable published minutes');
}
