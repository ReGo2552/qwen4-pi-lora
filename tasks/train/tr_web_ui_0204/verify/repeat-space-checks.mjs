const cases = [
  {
    "a": "11 3",
    "b": "space 2",
    "want": "0.0 4.0 8.0"
  },
  {
    "a": "10 4",
    "b": "round 6",
    "want": "0.0 3.3 6.7"
  },
  {
    "a": "2 5",
    "b": "space -1",
    "want": "-1.0"
  },
  {
    "a": "14 9",
    "b": "round 0",
    "want": "0.0 7.0"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'repeat-space '+what);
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
  await doIt('capture');await sample(1);await doIt('capture');
await doIt('rewind');same(await result(),cases[0].want,'first still');
await doIt('step');same(await result(),cases[1].want,'last still');
await doIt('step');same(await result(),cases[0].want,'wrap once');
}
