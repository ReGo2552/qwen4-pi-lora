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

  eq(await texts('#site option'), 'Рынок|Ратуша', 'initial sites');
  await pick('#site', 'b2');
  eq(await t('#address'), 'Мирная 9', 'address follows site');
  await pick('#city', 'lake');
  eq(await texts('#site option'), 'Маяк|Порт|Сад', 'options replaced');
  eq(await t('#address'), 'Островная 6', 'default city address');
  await pick('#site', 'l3');
  await pick('#city', 'birch');
  eq(await v('#site'), 'b2', 'return restores remembered city site');
  await pick('#city', 'lake');
  eq(await t('#address'), 'Луговая 3', 'second city independently remembered');
}
