export async function run(page, {expect}) {
  const samples = [["000\n135", "none\n1 2 3"], ["0223\n1000", "2 4\n1"]];
  const field = page.locator("#shadow-box-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#shadow-box-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/shadow-box" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["shadow-box-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
