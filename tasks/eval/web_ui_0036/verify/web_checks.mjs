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

  const selected = () => texts('#section button[aria-current=page]');
  const jump = async (h) => {
    await page.evaluate(
      (h) =>
        new Promise((r) => {
          window.addEventListener('hashchange', () => setTimeout(r, 0), { once: true });
          location.hash = h;
        }),
      h
    );
  };
  await click('#section [data-page=sketches]');
  await click('#section [data-page=glossary]');
  const count = await page.evaluate(() => history.length);
  await click('#section [data-page=glossary]');
  eq(
    await page.evaluate(() => history.length),
    count,
    'reselection is not another entry'
  );
  await page.goBack();
  eq(await t('#headline'), 'Sketches', 'Back restores section');
  eq(await selected(), 'Sketches', 'Back updates current location');
  await page.goForward();
  eq(await t('#headline'), 'Glossary', 'Forward restores section');
  await jump('unknown');
  eq(await selected(), 'Index', 'unknown hash fallback');
  eq(
    await page.evaluate(() => location.hash),
    '#unknown',
    'does not rewrite external hash'
  );
  await jump('sketches');
  await page.reload();
  eq(await t('#headline'), 'Sketches', 'direct reload of a deep link');
}
