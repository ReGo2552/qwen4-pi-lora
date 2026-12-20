export async function run(page, {expect}) {
  const samples = [["2 -2", "center:0"], ["-3 2\n0 1", "left:4"]];
  const field = page.locator("#stereo-meter-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#stereo-meter-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/stereo-meter" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["stereo-meter-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill("discard this"); await page.locator("#sample-button").click();
  expect.equal(await field.inputValue(),samples[1][0],"load published sample");
  expect.ok(await field.evaluate(e=>document.activeElement===e),"input focused");
  expect.equal(await view.textContent(),samples[1][1],"preview preserved");
}
