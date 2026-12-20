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

  const rows = p('#pairs li');
  const f = (i, col) => rows.nth(i).locator('[data-col=' + col + ']');
  await f(0, 'term').fill(' pine ');
  await f(0, 'meaning').fill(' sosna ');
  await click('#add');
  await f(1, 'term').fill(' oak ');
  await f(1, 'meaning').fill(' dub ');
  await click('#add');
  await f(2, 'term').fill('skipped');
  await click('#export');
  eq(
    await v('#result'),
    'pine\tsosna\noak\tdub',
    'export complete trimmed drafts in order'
  );
  eq(await f(1, 'term').inputValue(), ' oak ', 'preserves live draft text');
  await rows.nth(0).locator('[data-remove]').click();
  await click('#export');
  eq(await v('#result'), 'oak\tdub', 'deletion does not lose next row');
  await rows.nth(1).locator('[data-remove]').click();
  await rows.first().locator('[data-remove]').click();
  eq(await rows.count(), 1, 'last removal replaces with empty row');
  eq(await f(0, 'term').inputValue(), '', 'replacement begins empty');
}
