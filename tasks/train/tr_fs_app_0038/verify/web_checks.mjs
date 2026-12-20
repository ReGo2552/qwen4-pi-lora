export async function run(page, {expect}) {
  const samples = [["2 2 4\n-1 -1 -2", "same"], ["0 1 2\n0 1 3", "parallel"]];
  const field = page.locator("#horizon-vanish-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#horizon-vanish-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/horizon-vanish" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["horizon-vanish-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill("discard this"); await page.locator("#sample-button").click();
  expect.equal(await field.inputValue(),samples[1][0],"load published sample");
  expect.ok(await field.evaluate(e=>document.activeElement===e),"input focused");
  expect.equal(await view.textContent(),samples[1][1],"preview preserved");
}
