export async function run(page, {expect}) {
  const samples = [["((2)*3)4", "10"], ["2(34)*2", "16"]];
  const field = page.locator("#wire-mobile-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#wire-mobile-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/wire-mobile" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["wire-mobile-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill(samples[0][0]);
  const keyRequest = page.waitForRequest(r => new URL(r.url()).pathname === "/api/wire-mobile");
  await field.press("Control+Enter"); await keyRequest;
  await page.waitForFunction(([id,w])=>document.getElementById(id).textContent===w,["wire-mobile-result",samples[0][1]]);
  expect.equal(await field.inputValue(),samples[0][0],"keyboard submit preserves input");
}
