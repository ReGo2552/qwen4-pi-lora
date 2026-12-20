export async function run(page, {expect}) {
  const samples = [["-2,2 -1,0 0,6", "-2:2"], ["0,0 1,1 3,2", "0:0 1:1"]];
  const field = page.locator("#footlight-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#footlight-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/footlight" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["footlight-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
