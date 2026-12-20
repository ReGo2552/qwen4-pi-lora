export async function run(page, {expect}) {
  const samples = [["1 0 2", "none"], ["2 3 1 1 4", "2"]];
  const field = page.locator("#stone-skips-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#stone-skips-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/stone-skips" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["stone-skips-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
