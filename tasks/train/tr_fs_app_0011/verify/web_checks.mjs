export async function run(page, {expect}) {
  const samples = [["0 1 2 3", "0"], ["3 0 1 0 2", "5"]];
  const field = page.locator("#sand-cast-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#sand-cast-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/sand-cast" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["sand-cast-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
