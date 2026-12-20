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

  const pos = () =>
    p('#chips button').evaluateAll((ns) =>
      ns.map((n) => {
        const r = n.getBoundingClientRect();
        return [r.top, r.right, n.scrollWidth, n.clientWidth, r.height];
      })
    );
  let a = await pos();
  ok(
    a.length === 4 && a.every((x) => Math.abs(x[0] - a[0][0]) < 2),
    'four desktop tags in one row'
  );
  const tall = a[0][4];
  await page.setViewportSize({ width: 390, height: 844 });
  await p('#more').check();
  a = await pos();
  ok(
    a.length === 7 && a[a.length - 1][0] > a[0][0] + 2,
    'expanded labels wrap at narrow width'
  );
  ok(
    a.every((x) => x[1] <= 391 && x[2] <= x[3] + 1 && Math.abs(x[4] - tall) < 3),
    'no clipped, wrapped or off-page labels'
  );
  await p('#chips button').last().click();
  eq(await t('#picked'), 'Избранное', 'last wrapped chip clickable');
  await p('#more').uncheck();
  a = await pos();
  ok(
    a.length === 4 && a.some((x) => x[0] > a[0][0] + 2),
    'base set also wraps on mobile'
  );
}
