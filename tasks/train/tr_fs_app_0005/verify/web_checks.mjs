export async function run(page, {expect}) {
  const samples = [["ё", "0"], ["AAABB", "2"]];
  const field = page.locator("#seam-finger-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#seam-finger-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/seam-finger" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["seam-finger-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
