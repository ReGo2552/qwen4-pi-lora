export async function run(page, {expect}) {
  const samples = [["one two three\none two three", "0"], ["A B C D\nD B A C", "4"]];
  const field = page.locator("#crossed-ribbons-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#crossed-ribbons-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/crossed-ribbons" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["crossed-ribbons-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  const event = page.waitForEvent("download");
  await page.locator("#save-text").click(); const download = await event;
  expect.equal(download.suggestedFilename(),"crossed-ribbons.txt","download name");
  const fs = await import("node:fs/promises");
  expect.equal(await fs.readFile(await download.path(),"utf8"),samples[1][1],"downloaded result");
}
