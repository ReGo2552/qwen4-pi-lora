const cases = [
  {
    "a": "0 0",
    "b": "M:4,2 h:-2 v:3 z l:1,-1",
    "want": "4,2 2,2 2,5 4,2 5,1"
  },
  {
    "a": "1 1",
    "b": "l:2,3 z h:1",
    "want": "3,4 1,1 2,1"
  },
  {
    "a": "2 0",
    "b": "M:0,1 M:8,5 z",
    "want": "0,1 8,5 8,5"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'path-return '+what);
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
  await doIt('stamp');await sample(1);await doIt('stamp');await doIt('back');
same(await result(),cases[0].want,'backward step');
await doIt('stamp');await doIt('back');
same(await result(),cases[0].want,'truncated old future');
}
