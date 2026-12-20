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

  const file = (name, s) => ({ name, mimeType: 'text/plain', buffer: Buffer.from(s) });
  await p('#files').setInputFiles([file('memo.txt', 'abc'), file('other.txt', 'xy')]);
  eq(await t('#total'), '5', 'initial bytes');
  await p('#files').setInputFiles([file('memo.txt', 'abc'), file('memo.txt', 'abcdef')]);
  eq(await t('#total'), '11', 'same-name different-size retained');
  eq(await p('#attachments li').count(), 3, 'exact duplicate ignored');
  await p('#attachments li').first().getByRole('button', { name: 'Убрать' }).click();
  eq(await t('#total'), '8', 'remove one precise file');
  await p('#files').setInputFiles(file('memo.txt', 'abc'));
  eq(
    await texts('#attachments li'),
    'other.txt (2 B) Убрать|memo.txt (6 B) Убрать|memo.txt (3 B) Убрать',
    'readded file at tail'
  );
}
