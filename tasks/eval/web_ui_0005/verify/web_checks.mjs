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

  const b = (id) => '#routes button[data-id="' + id + '"]';
  await click(b('fern'));
  await click(b('ridge'));
  await page.reload();
  await p('#only').check();
  eq(
    await texts('#routes button'),
    'Fern walk|North ridge',
    'both favorites survive reload'
  );
  await click(b('fern'));
  eq(await texts('#routes button'), 'North ridge', 'removing one preserves another');
  await page.reload();
  eq(await p(b('fern')).getAttribute('aria-pressed'), 'false', 'removal persists');
  eq(await p(b('ridge')).getAttribute('aria-pressed'), 'true', 'other favorite persists');
}
