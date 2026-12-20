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

  const seed = async (a, b) => {
    await page.evaluate(
      ([a, b]) => {
        for (const [k, val] of [
          ['reader.v1', a],
          ['reader.v2', b]
        ]) {
          if (val === null) localStorage.removeItem(k);
          else localStorage.setItem(k, val);
        }
      },
      [a, b]
    );
    await page.reload();
  };
  const saved = () =>
    page.evaluate(() => {
      const s = JSON.parse(localStorage.getItem('reader.v2'));
      return s.size + '/' + s.theme;
    });
  await seed('{"large":true,"night":true}', 'not JSON');
  eq(await saved(), '20/ink', 'recover by migrating valid legacy fields');
  eq(await v('#theme'), 'ink', 'control agrees with migration');
  await seed('{"large":true,"night":true}', '{"size":24,"theme":"sage"}');
  eq(await v('#size'), '24', 'valid v2 takes precedence');
  const before = await p('#sample').evaluate((e) => getComputedStyle(e).backgroundColor);
  await pick('#theme', 'paper');
  await pick('#size', '16');
  const after = await p('#sample').evaluate((e) => [
    getComputedStyle(e).backgroundColor,
    getComputedStyle(e).fontSize
  ]);
  ok(after[0] !== before && after[1] === '16px', 'live typography and background update');
  eq(await saved(), '16/paper', 'new controls persist');
  await seed('{"night":"yes","large":false}', '{"size":"24","theme":"sage"}');
  eq(await saved(), '16/paper', 'ill-typed saved settings rejected');
}
