export async function run(page, {expect}) {
  const samples = [["XXX\nOOO\n...", "X:1 O:1"], ["..X\n.X.\nX..", "X:1 O:0"]];
  const field = page.locator("#line-game-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#line-game-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/line-game" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["line-game-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#clip").click(); await page.locator("#clip").click();
  expect.equal(JSON.stringify(await page.locator("#pins li").allTextContents()),JSON.stringify([samples[1][1], samples[1][1]]),"append two pinned results");
}
