export async function run(page, {expect}) {
  const samples = [["7 3 2 1", "3 2 1 0"], ["4 2 2 5", "3 1 1 0"]];
  const field = page.locator("#sightline-rank-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#sightline-rank-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/sightline-rank" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["sightline-rank-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
