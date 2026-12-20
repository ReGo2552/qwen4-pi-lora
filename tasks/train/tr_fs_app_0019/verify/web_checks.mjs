export async function run(page,{expect}) {
  const sel=page.locator("#card");
  await sel.selectOption("c5"); await page.locator("#name").fill("Zinc");
  await page.locator("#rename button").click();
  await page.waitForFunction(()=>document.querySelector('#card option:last-child')?.textContent==="Zinc");
  expect.equal(await sel.inputValue(),"c5","stable id survives reorder");
  expect.equal(await page.locator("#name").inputValue(),"Zinc","correct form after move");
  await sel.selectOption("c8");await page.locator("#name").fill("Amber");
  await page.locator("#rename button").click();
  await page.waitForFunction(()=>document.querySelectorAll("#card option")[1]?.textContent==="Amber");
  expect.equal(await sel.inputValue(),"c8","duplicate titles do not select a different row");
  expect.equal(JSON.stringify(await sel.locator("option").evaluateAll(nodes=>nodes.map(n=>n.value))),JSON.stringify(["c2","c8","c5"]),"persisted sort");
}
