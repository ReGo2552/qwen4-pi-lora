export async function run(page, {expect}) {
  const samples = [["-2 1\n-2 3\n0 3\n0 1", "8"], ["1 1\n4 1\n1 3", "6"]];
  const field = page.locator("#tile-area-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#tile-area-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/tile-area" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["tile-area-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill("discard this"); await page.locator("#sample-button").click();
  expect.equal(await field.inputValue(),samples[1][0],"load published sample");
  expect.ok(await field.evaluate(e=>document.activeElement===e),"input focused");
  expect.equal(await view.textContent(),samples[1][1],"preview preserved");
}
