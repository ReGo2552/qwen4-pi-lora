export async function run(page, {expect}) {
  const samples = [["123\n2.1\n312", "3"], ["12\n2.", "1"]];
  const field = page.locator("#latin-tile-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#latin-tile-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/latin-tile" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["latin-tile-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
