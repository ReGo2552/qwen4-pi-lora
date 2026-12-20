export async function run(page, {expect}) {
  const samples = [["0 4 4 4", "4:3"], ["2 1 2", "1:1\n2:2"]];
  const field = page.locator("#melt-ladder-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#melt-ladder-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/melt-ladder" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["melt-ladder-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
