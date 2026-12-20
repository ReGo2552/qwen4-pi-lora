export async function run(page, {expect}) {
  const samples = [["r r b\nr x b r r", "b r r"], ["a b\na b c b a", "a b"]];
  const field = page.locator("#pearl-window-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#pearl-window-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/pearl-window" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["pearl-window-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await field.fill(samples[0][0]);
  const keyRequest = page.waitForRequest(r => new URL(r.url()).pathname === "/api/pearl-window");
  await field.press("Control+Enter"); await keyRequest;
  await page.waitForFunction(([id,w])=>document.getElementById(id).textContent===w,["pearl-window-result",samples[0][1]]);
  expect.equal(await field.inputValue(),samples[0][0],"keyboard submit preserves input");
}
