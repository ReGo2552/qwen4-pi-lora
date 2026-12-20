export async function run(page,{expect}) {
  const left=page.locator('[data-desk="left"]'),right=page.locator('[data-desk="right"]');
  async function saved(side,n){await page.waitForFunction(([s,v])=>document.querySelector('[data-desk="'+s+'"] output')?.value===v,[side,String(n)])}
  await saved("left",0);await saved("right",0);
  await left.locator("input").fill("7");await left.locator("[data-set]").click();await saved("left",7);
  await right.locator("input").fill("-4");await right.locator("[data-set]").click();await saved("right",-4);
  await left.locator("input").fill("91");
  await right.locator("[data-reset]").click();await saved("right",0);
  expect.equal(await left.locator("input").inputValue(),"91","neighbor draft intact");
  expect.equal(await left.locator("output").textContent(),"7","neighbor reading intact");
  await page.reload();await saved("left",7);await saved("right",0);
}
