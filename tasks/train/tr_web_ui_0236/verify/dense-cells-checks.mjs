const cases = [
  {
    "a": "3 2 1",
    "b": "4 dense",
    "want": "0:0 1:0 0:3"
  },
  {
    "a": "3 2 1",
    "b": "4 sparse",
    "want": "0:0 1:0 1:2"
  },
  {
    "a": "7 0 1",
    "b": "3 dense",
    "want": "0:0 1:0 1:1"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'dense-cells '+what);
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
