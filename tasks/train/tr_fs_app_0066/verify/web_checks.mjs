export async function run(page, {expect}) {
  const samples = [["1 0\n1 0", "none"], ["4 3\n1 2\n2 4", "1"]];
  const field = page.locator("#paper-cabinet-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#paper-cabinet-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/paper-cabinet" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["paper-cabinet-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  expect.equal(await page.locator("#measure").textContent(),String(Array.from(samples[1][1]).length),"Unicode length");
}
