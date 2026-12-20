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

  const f = (x) => p('#avoid input[value="' + x + '"]');
  await f('milk').check();
  eq(await texts('#menu li'), 'Батончик|Пралине|Гранола', 'single exclusion');
  await f('nuts').check();
  eq(await texts('#menu li'), 'Гранола', 'exclude union, not only intersection');
  await f('oats').check();
  ok(await p('#empty').isVisible(), 'empty message');
  await f('milk').uncheck();
  eq(await texts('#menu li'), 'Мусс', 'remaining exclusions still apply');
  ok(!(await p('#empty').isVisible()), 'empty message clears');
}
