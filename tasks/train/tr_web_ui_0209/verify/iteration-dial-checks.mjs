const cases = [
  {
    "a": "4 2",
    "b": "alternate-reverse 0 1 4 6 8 10",
    "want": "100 75 0 50 100 100"
  },
  {
    "a": "4 1.5",
    "b": "normal 4 5 6 9",
    "want": "0 25 50 50"
  },
  {
    "a": "2 1",
    "b": "reverse -1 0 1 2 7",
    "want": "100 100 50 0 0"
  },
  {
    "a": "3 3",
    "b": "alternate 0 3 6 9",
    "want": "0 100 0 100"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'iteration-dial '+what);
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
