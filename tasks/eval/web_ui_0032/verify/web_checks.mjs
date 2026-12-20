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

  const add = async (a, b) => {
    await fill('#from', a);
    await fill('#until', b);
    await click('#book');
    return t('#message');
  };
  eq(await add('10:00', '13:15'), 'Booked', 'may touch both neighboring endpoints');
  eq(
    await texts('#slots li'),
    '09:00–10:00|10:00–13:15|13:15–14:00',
    'inserts chronologically'
  );
  eq(await add('13:50', '14:10'), 'Conflict', 'overlap with later row');
  eq(await add('09:30', '09:30'), 'Invalid time', 'zero duration');
  eq(await add('', '18:00'), 'Invalid time', 'missing field');
  eq(await p('#slots li').count(), 3, 'rejections keep bookings intact');
}
