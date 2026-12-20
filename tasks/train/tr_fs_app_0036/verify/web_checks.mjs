export async function run(page, {expect}) {
  const samples = [["oo.\n.oo", "1"], ["o.\n.o", "2"]];
  const field = page.locator("#bubble-clusters-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#bubble-clusters-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/bubble-clusters" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["bubble-clusters-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  expect.equal(await page.locator("#measure").textContent(),String(Array.from(samples[1][1]).length),"Unicode length");
}
