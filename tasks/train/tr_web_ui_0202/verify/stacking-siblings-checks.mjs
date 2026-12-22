const cases = [
  {
    "a": "A:0 B:1",
    "b": "B/out:0 A/mark:4 A/wash:-9",
    "want": "wash/mark/out"
  },
  {
    "a": "A:2 B:-1 C:2",
    "b": "C/top:0 B/back:80 A/left:6 A/right:6",
    "want": "back/left/right/top"
  },
  {
    "a": "Z:0",
    "b": "X/orphan:0 Z/first:1 Z/second:1",
    "want": "first/second"
  },
  {
    "a": "M:0 N:1",
    "b": "N/lid:-9 M/body:4",
    "want": "body/lid"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'stacking-siblings '+what);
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
  await doIt('add');await sample(1); await doIt('add');
await part.locator('[data-entries]').selectOption('0');
await doIt('discard');await sample(0); await doIt('recall');
same(await result(),cases[1].want,'remaining journal entry');
}
