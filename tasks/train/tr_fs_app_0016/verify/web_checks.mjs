export async function run(page, {expect}) {
  const samples = [["2 2", "X."], ["2 3", "X.ABA."]];
  const field = page.locator("#handpan-cycle-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#handpan-cycle-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/handpan-cycle" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["handpan-cycle-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
