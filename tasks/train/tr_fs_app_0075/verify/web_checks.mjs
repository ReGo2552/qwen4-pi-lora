export async function run(page, {expect}) {
  const samples = [["5 4 3", "right"], ["3 1 2", "flat"]];
  const field = page.locator("#set-square-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#set-square-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/set-square" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["set-square-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill(samples[0][0]);
  const keyRequest = page.waitForRequest(r => new URL(r.url()).pathname === "/api/set-square");
  await field.press("Control+Enter"); await keyRequest;
  await page.waitForFunction(([id,w])=>document.getElementById(id).textContent===w,["set-square-result",samples[0][1]]);
  expect.equal(await field.inputValue(),samples[0][0],"keyboard submit preserves input");
}
