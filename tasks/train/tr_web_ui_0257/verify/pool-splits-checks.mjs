const cases = [
  {
    "a": "5123 10120 14999",
    "b": "2 1 4",
    "want": "49.97 51.23 _"
  },
  {
    "a": "999 2000",
    "b": "0 2 2",
    "want": "_ 10.01 10.01"
  },
  {
    "a": "30 55",
    "b": "1",
    "want": "0.30"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'pool-splits '+what);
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
