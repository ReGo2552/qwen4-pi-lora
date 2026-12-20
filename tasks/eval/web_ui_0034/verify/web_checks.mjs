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

  const edit = (sku, s) => fill('#items input[data-sku="' + sku + '"]', s);
  await edit('chalk', '1');
  await edit('paper', '10');
  await edit('pin', '5');
  eq(await t('#packs'), '4', 'each requested SKU rounds up independently');
  eq(await t('#actual'), '24', 'physical pieces');
  eq(await t('#spare'), '8', 'surplus');
  await edit('pin', '4');
  eq(await t('#packs'), '3', 'decreasing to exact multiple');
  await edit('chalk', '');
  eq(await t('#actual'), '14', 'empty line does not ship');
  eq(await t('#spare'), '0', 'exact request');
}
