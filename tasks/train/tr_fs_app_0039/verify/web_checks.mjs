export async function run(page, {expect}) {
  const samples = [["2 8 4 6 3 1", "4"], ["5 4 4 2", "3"]];
  const field = page.locator("#steeple-blocks-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#steeple-blocks-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/steeple-blocks" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["steeple-blocks-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill(samples[0][0]);
  const keyRequest = page.waitForRequest(r => new URL(r.url()).pathname === "/api/steeple-blocks");
  await field.press("Control+Enter"); await keyRequest;
  await page.waitForFunction(([id,w])=>document.getElementById(id).textContent===w,["steeple-blocks-result",samples[0][1]]);
  expect.equal(await field.inputValue(),samples[0][0],"keyboard submit preserves input");
}
