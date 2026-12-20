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

  const choose = (id) => click('#poll button[data-film="' + id + '"]');
  eq(await t('#votes'), '13', 'original total');
  await choose('fog');
  await choose('bay');
  eq(
    await texts('#scores li'),
    'Туман: 4|Бухта: 8|Ясень: 2',
    'transfer without extra vote'
  );
  eq(await t('#votes'), '14', 'one active ballot');
  await choose('bay');
  eq(await t('#votes'), '13', 'repeated vote cancels');
  eq(
    await p('#poll button[aria-pressed=true]').count(),
    0,
    'no selected film after cancel'
  );
}
