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

  const bottom = () =>
    p('#shelf article button').evaluateAll((ns) =>
      ns.map((n) => n.getBoundingClientRect().bottom)
    );
  const straight = async () => {
    const y = await bottom();
    ok(
      y.length === 3 && Math.max(...y) - Math.min(...y) <= 2,
      'actions align across row'
    );
  };
  await straight();
  await p('#detail').check();
  await straight();
  await p('#shelf article button').nth(1).click();
  eq(await t('#chosen'), 'Коллаж', 'correct workshop chosen');
  await page.setViewportSize({ width: 390, height: 844 });
  const rects = await p('#shelf article').evaluateAll((ns) =>
    ns.map((n) => {
      const r = n.getBoundingClientRect(),
        p = n.querySelector('p').getBoundingClientRect(),
        b = n.querySelector('button').getBoundingClientRect();
      return [r.top, r.bottom, p.bottom, b.top];
    })
  );
  ok(
    rects.every((r, i) => r[2] <= r[3] + 1 && (!i || r[0] >= rects[i - 1][1])),
    'mobile reading and action order'
  );
}
