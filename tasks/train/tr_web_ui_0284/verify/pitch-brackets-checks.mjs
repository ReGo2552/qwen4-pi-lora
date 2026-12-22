const cases = [
  {
    "a": "A:a B:b",
    "b": "open no-open reset close open",
    "want": "AA"
  },
  {
    "a": "L:l M:m",
    "b": "close no-open open close close",
    "want": "Mml"
  },
  {
    "a": "x:X",
    "b": "no-close close",
    "want": "-"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'pitch-brackets '+what);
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
  await doIt('clear');await part.locator('[data-op="no-open"]').click();await part.locator('[data-op="open"]').click();
same(await part.locator('[data-depth]').textContent(),'2','silent opening still nests');same(await result(),'B','inner quotation mark');
await part.locator('[data-op="no-close"]').click();same(await part.locator('[data-depth]').textContent(),'1','silent close');
}
