const cases = [
  {
    "a": "60 64",
    "b": "0:-2 1:-1 / 00 10 11",
    "want": "61,65;59,63;57,61"
  },
  {
    "a": "40",
    "b": "-3:0 / 0 1",
    "want": "37;40"
  },
  {
    "a": "5 7",
    "b": "2:1 0:3 / 01 10",
    "want": "10,12;6,8"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'reed-stops '+what);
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
