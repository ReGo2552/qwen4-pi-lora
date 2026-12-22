const cases = [
  {
    "a": "12 2 5 5 0 12 18",
    "b": "2 RTL",
    "want": "0 14 20 24"
  },
  {
    "a": "12 5 2",
    "b": "1 LTR",
    "want": "0 2 5 12"
  },
  {
    "a": "10 1 2",
    "b": "0.1 LTR",
    "want": "0 0 0 1"
  },
  {
    "a": "9 2 4",
    "b": "1 RTL",
    "want": "0 5 7 9"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'ligature-caret '+what);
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
  await doIt('save0');await sample(1);await doIt('save1');await doIt('exchange');
await doIt('use0');same(await result(),cases[1].want,'moved B to A');
await doIt('use1');same(await result(),cases[0].want,'preserved former A');
}
