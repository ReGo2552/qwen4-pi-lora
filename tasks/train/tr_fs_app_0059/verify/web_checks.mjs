export async function run(page, {expect}) {
  const samples = [["3 1 9 2", "9"], ["2 8 7 1 2", "2"]];
  const field = page.locator("#daily-bouquet-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#daily-bouquet-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/daily-bouquet" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["daily-bouquet-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  const event = page.waitForEvent("download");
  await page.locator("#save-text").click(); const download = await event;
  expect.equal(download.suggestedFilename(),"daily-bouquet.txt","download name");
  const fs = await import("node:fs/promises");
  expect.equal(await fs.readFile(await download.path(),"utf8"),samples[1][1],"downloaded result");
}
