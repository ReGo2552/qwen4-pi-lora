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

  const rects = async () =>
    Promise.all(['#left', '#right', '#summary', '#submit'].map(box));
  let [l, r, s, b] = await rects();
  ok(Math.abs(l.y - r.y) < 2 && l.x + l.width <= r.x + 1, 'desktop paired fields');
  ok(
    s.y >= l.y + l.height - 1 &&
      b.y >= s.y + s.height - 1 &&
      s.x <= l.x + 1 &&
      s.x + s.width >= r.x + r.width - 1 &&
      b.width >= s.width - 2,
    'each feedback row spans both columns'
  );
  await click('#submit');
  eq(await t('#summary'), 'Заполните оба поля', 'inline invalid submission');
  await page.setViewportSize({ width: 390, height: 844 });
  const order = await rects();
  ok(
    order.every((x, i) => !i || x.y >= order[i - 1].y + order[i - 1].height - 1),
    'mobile form stacks each row'
  );
  await fill('#code', ' A7 ');
  await fill('#title', ' Мост ');
  await click('#submit');
  eq(await t('#summary'), 'Принято: A7 · Мост', 'valid form still works');
  eq(await v('#code'), ' A7 ', 'values retained');
}
