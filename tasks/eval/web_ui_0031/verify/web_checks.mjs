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

  const rows = () =>
    p('#preview tbody tr').evaluateAll((ns) =>
      ns.map((n) => [...n.querySelectorAll('td')].map((e) => e.textContent))
    );
  await fill('#source', 'A;"red; blue";\n\nB;"She said ""yes""";8');
  await click('#parse');
  eq(
    JSON.stringify(await rows()),
    JSON.stringify([
      ['A', 'red; blue', ''],
      ['B', 'She said "yes"', '8']
    ]),
    'decode quotes, empty cells and embedded delimiters'
  );
  await fill('#source', 'New;2\nX;"open');
  await click('#parse');
  ok(await p('#error').isVisible(), 'reports malformed row');
  eq((await rows())[1][0], 'B', 'retains last valid preview atomically');
  await fill('#source', ';ok;');
  await click('#parse');
  ok(!(await p('#error').isVisible()), 'valid edit clears alert');
  eq(JSON.stringify(await rows()), JSON.stringify([['', 'ok', '']]), 'edge empty cells');
}
