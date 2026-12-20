export async function run(page, {expect}) {
  const samples = [["7 7 3 3 6", "21"], ["5 5 5 5 2 2", "25"]];
  const field = page.locator("#picture-frame-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#picture-frame-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/picture-frame" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["picture-frame-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  expect.equal(await page.locator("#measure").textContent(),String(Array.from(samples[1][1]).length),"Unicode length");
}
