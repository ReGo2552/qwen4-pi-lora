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

  const nodes = () =>
    p('#tree li[data-id]').evaluateAll((ns) => ns.map((n) => n.dataset.id).join('|'));
  const flip = (id) => click('#tree [data-toggle="' + id + '"]');
  eq(await nodes(), 'paper|audio', 'initial roots');
  await flip('paper');
  await flip('desk');
  await flip('audio');
  eq(await nodes(), 'paper|desk|log|map|folio|audio|reel', 'expanded preorder');
  await flip('paper');
  eq(await nodes(), 'paper|audio|reel', 'closing one root preserves sibling');
  await flip('paper');
  eq(await nodes(), 'paper|desk|log|map|folio|audio|reel', 'nested openness restored');
  eq(
    await p('#tree [data-toggle=desk]').getAttribute('aria-expanded'),
    'true',
    'disclosure state'
  );
  eq(await p('#tree li[data-id=map] button').count(), 0, 'leaf has no disclosure');
}
