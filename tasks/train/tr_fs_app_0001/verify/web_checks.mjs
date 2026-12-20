export async function run(page, {expect}) {
  const samples = [["2\nBA", "BA\nAAB\nABABA"], ["2\nA", "A\nAB\nABA"]];
  const field = page.locator("#leaf-press-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#leaf-press-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/leaf-press" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["leaf-press-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
