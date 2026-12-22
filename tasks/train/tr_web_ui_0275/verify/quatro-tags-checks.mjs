const cases = [
  {
    "a": "0101 0111 0100 0110",
    "b": "0 1 2 3",
    "want": "0=0 1=1"
  },
  {
    "a": "0000 1111 1001 0110",
    "b": "0 1 1 2",
    "want": "invalid"
  },
  {
    "a": "0101 1010 1000 0111",
    "b": "0 1 2 3",
    "want": "-"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'quatro-tags '+what);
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
  same(await part.locator('[data-do="apply"]').isDisabled(),true,'requires four pieces');
for(const i of [3,0,2,1])await part.locator('[data-piece="'+i+'"]').click();
await doIt('apply');same(await inputB.inputValue(),'3 0 2 1','kept pick order');
}
