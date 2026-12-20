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

  await fill(
    '#raw',
    ' Анна  Романова \n\n АННА   Р о  \nанна Романова\n  Max Franz \nMax   Franz'
  );
  eq(
    await texts('#names li'),
    'Анна Романова|АННА Р о|Max Franz',
    'normalize then deduplicate keeping first spelling'
  );
  eq(await t('#stats'), '3 / 5', 'count nonblank vs unique');
  await fill('#raw', '\n \n');
  eq(await p('#names li').count(), 0, 'whitespace-only is empty');
  eq(await t('#stats'), '0 / 0', 'counts reset');
}
