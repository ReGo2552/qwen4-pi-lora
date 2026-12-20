export async function run(page, {expect}) {
  const samples = [["4 2\n-1 3", "right 5"], ["-3 2\n2 3", "balanced"]];
  const field = page.locator("#hanger-level-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#hanger-level-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/hanger-level" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["hanger-level-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
