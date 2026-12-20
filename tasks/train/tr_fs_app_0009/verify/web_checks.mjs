export async function run(page, {expect}) {
  const samples = [["AAB\nββ", "1\n1"], ["ABBA\nABC", "2\n0"]];
  const field = page.locator("#mirror-gauge-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#mirror-gauge-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/mirror-gauge" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["mirror-gauge-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
