export async function run(page, {expect}) {
  const samples = [["1 -4\n3 0", "-8"], ["0 2\n2 3\n3 1", "14"]];
  const field = page.locator("#ink-trapezoid-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#ink-trapezoid-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/ink-trapezoid" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["ink-trapezoid-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  expect.equal(await page.locator("#measure").textContent(),String(Array.from(samples[1][1]).length),"Unicode length");
}
