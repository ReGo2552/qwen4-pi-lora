export async function run(page,{expect}) {
  const frame=page.frameLocator("#proof"), attached=frame.locator("#attach"), status=frame.locator("#received");
  await frame.locator("#sheet").filter({hasText:"Лён"}).waitFor();
  await page.locator("#palette").selectOption("tea");
  expect.equal(await status.textContent(),"waiting","nothing painted before readiness");
  await attached.click();
  await status.filter({hasText:"tea"}).waitFor();
  expect.equal(await frame.locator("body").evaluate(el=>getComputedStyle(el).backgroundColor),"rgb(206, 217, 184)","the first ready frame keeps preselected tea");
  await page.locator("#palette").selectOption("rose");
  await status.filter({hasText:"rose"}).waitFor();
  const next=page.waitForRequest(r=>new URL(r.url()).pathname==="/frames/vellum");
  await page.locator("#paper").selectOption("vellum");await next;
  await frame.locator("#sheet").filter({hasText:"Калька"}).waitFor();
  expect.equal(await status.textContent(),"waiting","new frame has its own handshake");
  expect.equal(await page.locator("#palette").inputValue(),"rose","chosen palette stays selected while changing paper");
  await attached.click();await status.filter({hasText:"rose"}).waitFor();
  expect.equal(await frame.locator("body").evaluate(el=>getComputedStyle(el).backgroundColor),"rgb(232, 198, 187)","new frame picked up retained rose");
}
