const cases = [
  {
    "a": "0:4:a 4:6:b 3:1:c 1:5:d",
    "b": "1 11",
    "want": "a:1 b:1 c:11 d:2"
  },
  {
    "a": "5:2:a 2:2:z 1:4:b 3:6:c",
    "b": "3 8",
    "want": "a:8 b:3 c:4"
  },
  {
    "a": "2:3:x 1:2:y 3:1:z",
    "b": "0 -3",
    "want": "x:0 y:0 z:-3"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'gliss-lanes '+what);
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
