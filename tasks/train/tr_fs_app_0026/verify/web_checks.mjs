export async function run(page, {expect}) {
  const samples = [["01:02\n2:3\n1:4", "1:2\n2:3\n1:4"], ["2:1\nbad\n2:3\n3:4", "2:1\n~:3\n3:4"]];
  const field = page.locator("#shelf-notation-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#shelf-notation-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/shelf-notation" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["shelf-notation-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill("discard this"); await page.locator("#sample-button").click();
  expect.equal(await field.inputValue(),samples[1][0],"load published sample");
  expect.ok(await field.evaluate(e=>document.activeElement===e),"input focused");
  expect.equal(await view.textContent(),samples[1][1],"preview preserved");
}
