export async function run(page, {expect}) {
  const samples = [["1 3 0 1", "3"], ["3 2 2 2", "6"]];
  const field = page.locator("#colored-socks-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#colored-socks-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/colored-socks" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["colored-socks-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill("discard this"); await page.locator("#sample-button").click();
  expect.equal(await field.inputValue(),samples[1][0],"load published sample");
  expect.ok(await field.evaluate(e=>document.activeElement===e),"input focused");
  expect.equal(await view.textContent(),samples[1][1],"preview preserved");
}
