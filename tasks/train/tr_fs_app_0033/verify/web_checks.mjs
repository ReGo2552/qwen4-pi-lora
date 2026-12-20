export async function run(page, {expect}) {
  const samples = [["3\nR", "1 2"], ["4\nL\nLL", "1 2 1"]];
  const field = page.locator("#toggle-galton-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#toggle-galton-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/toggle-galton" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["toggle-galton-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill(samples[0][0]);
  const keyRequest = page.waitForRequest(r => new URL(r.url()).pathname === "/api/toggle-galton");
  await field.press("Control+Enter"); await keyRequest;
  await page.waitForFunction(([id,w])=>document.getElementById(id).textContent===w,["toggle-galton-result",samples[0][1]]);
  expect.equal(await field.inputValue(),samples[0][0],"keyboard submit preserves input");
}
