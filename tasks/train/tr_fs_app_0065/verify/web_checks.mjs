export async function run(page, {expect}) {
  const samples = [["1 3 2 4", "2 4"], ["5 1 3 3 1", "1"]];
  const field = page.locator("#rosette-peaks-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#rosette-peaks-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/rosette-peaks" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["rosette-peaks-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  const event = page.waitForEvent("download");
  await page.locator("#save-text").click(); const download = await event;
  expect.equal(download.suggestedFilename(),"rosette-peaks.txt","download name");
  const fs = await import("node:fs/promises");
  expect.equal(await fs.readFile(await download.path(),"utf8"),samples[1][1],"downloaded result");
}
