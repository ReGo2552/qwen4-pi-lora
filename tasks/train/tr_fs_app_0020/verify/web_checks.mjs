export async function run(page, {expect}) {
  const samples = [["EENW", "0,0 1,0 2,0 2,1 1,1"], ["NESW", "0,0"]];
  const field = page.locator("#maze-chalk-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#maze-chalk-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/maze-chalk" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["maze-chalk-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
