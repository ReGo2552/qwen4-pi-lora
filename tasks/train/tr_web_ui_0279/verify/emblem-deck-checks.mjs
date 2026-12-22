const cases = [
  {
    "a": "a a x/a y/z",
    "b": "0:1 2:2 0:2",
    "want": "a invalid invalid"
  },
  {
    "a": "a b/a b/c a",
    "b": "0:1 1:2",
    "want": "invalid a"
  },
  {
    "a": "ash/ash z",
    "b": "1:3 0:1",
    "want": "invalid ash"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'emblem-deck '+what);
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
  same(await part.locator('[data-do="compare"]').isDisabled(),true,'same card');
await part.locator('[data-side="right"]').selectOption('1');await doIt('compare');
same(await inputB.inputValue(),'0:1','selected distinct pair');same(await result(),'a','unique emblem');
}
