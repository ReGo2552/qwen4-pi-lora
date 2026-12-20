export async function run(page, {expect}) {
  const samples = [["Hi?", "Hi?"], ["yes!!??!", "yes!(2)?(2)!"]];
  const field = page.locator("#speech-echo-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#speech-echo-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/speech-echo" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["speech-echo-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  expect.equal(await page.locator("#measure").textContent(),String(Array.from(samples[1][1]).length),"Unicode length");
}
