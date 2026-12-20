export async function run(page, {expect}) {
  const samples = [["10 8 3 5", "7"], ["8 7 0 0 2", "3"]];
  const field = page.locator("#spool-pitch-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#spool-pitch-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/spool-pitch" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["spool-pitch-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
