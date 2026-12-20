export async function run(page, {expect}) {
  const samples = [["88 7", "4:17"], [" 01", "3:8"]];
  const field = page.locator("#segment-plaque-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#segment-plaque-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/segment-plaque" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["segment-plaque-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  const event = page.waitForEvent("download");
  await page.locator("#save-text").click(); const download = await event;
  expect.equal(download.suggestedFilename(),"segment-plaque.txt","download name");
  const fs = await import("node:fs/promises");
  expect.equal(await fs.readFile(await download.path(),"utf8"),samples[1][1],"downloaded result");
}
