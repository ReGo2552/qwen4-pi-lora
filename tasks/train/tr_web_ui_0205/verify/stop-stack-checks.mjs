const cases = [
  {
    "a": "0:0 4:8 4:20 6:40",
    "b": "0 2 4 5 7",
    "want": "0 4 20 30 40"
  },
  {
    "a": "0:0 6:60 3:90 10:100",
    "b": "6 8 10",
    "want": "90 95 100"
  },
  {
    "a": "2:6 8:18",
    "b": "-2 5 9",
    "want": "6 12 18"
  },
  {
    "a": "0:7 0:21",
    "b": "0 2",
    "want": "21 21"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'stop-stack '+what);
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
  await doIt('open');await part.locator('[data-stage]').fill(cases[1].b);
await doIt('cancel');same(await inputB.inputValue(),cases[0].b,'no premature commit');
await doIt('open');await part.locator('[data-stage]').fill(cases[1].b);await doIt('accept');
same(await inputB.inputValue(),cases[1].b,'committed draft');
}
