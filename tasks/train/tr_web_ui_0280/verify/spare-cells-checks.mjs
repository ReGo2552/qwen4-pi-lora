const cases = [
  {
    "a": "1 2",
    "b": "empty 2 4 5 8",
    "want": "yes yes no no"
  },
  {
    "a": "2 0",
    "b": "used -2 0 3 4",
    "want": "no no yes no"
  },
  {
    "a": "3 0",
    "b": "empty 1 2",
    "want": "no no"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'spare-cells '+what);
  async function sample(k) {
    await inputA.fill(cases[k].a);
    await inputB.fill(cases[k].b);
    await page.locator('button[type="submit"]').click();
  }
  for(const [k,item] of cases.entries()){
    await sample(k);
    same(await result(),item.want,'specimen '+k);
    same(await page.locator('.receipt dd').allTextContents().then(x=>x[1]),item.b,'input receipt');
  }
  const first=await page.locator('.sheet').boundingBox(),second=await page.locator('.readout').boundingBox();
  expect.ok(first && second,'visible workbench');
  if(viewport.width<600) expect.ok(second.y>=first.y+first.height-2,'stacked small screen');
  else expect.ok(second.x>=first.x+first.width-2,'large screen columns');
  await sample(0);
  await part.locator('[data-target]').selectOption('used');await part.locator('[data-run]').fill('8');await doIt('try');
same(await inputB.inputValue(),'used 8','single trial');same(await result(),'yes','occupied destination frees auxiliary column');
await part.locator('[data-run]').fill('0');same(await part.locator('[data-do="try"]').isDisabled(),true,'invalid trial disabled');
}
