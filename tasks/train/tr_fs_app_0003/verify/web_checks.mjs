export async function run(page, {expect}) {
  const samples = [["αβγ\n2", "αγβ"], ["ABCD\n1 2", "BCAD"]];
  const field = page.locator("#bell-change-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#bell-change-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/bell-change" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["bell-change-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
