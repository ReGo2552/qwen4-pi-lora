export async function run(page, {expect}) {
  const samples = [["1 1\nX 1 1 2 2\nY 0 0 4 4", "Y"], ["2 2\nblue 0 0 5 5\nred 0 0 2 2", "blue"]];
  const field = page.locator("#acetate-stack-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#acetate-stack-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/acetate-stack" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["acetate-stack-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  const event = page.waitForEvent("download");
  await page.locator("#save-text").click(); const download = await event;
  expect.equal(download.suggestedFilename(),"acetate-stack.txt","download name");
  const fs = await import("node:fs/promises");
  expect.equal(await fs.readFile(await download.path(),"utf8"),samples[1][1],"downloaded result");
}
