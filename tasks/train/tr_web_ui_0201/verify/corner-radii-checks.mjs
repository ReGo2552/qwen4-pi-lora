const cases = [
  {
    "a": "80 20",
    "b": "20 30 10 5",
    "want": "10.0 15.0 5.0 2.5"
  },
  {
    "a": "40 40",
    "b": "-6 0 0 0",
    "want": "0.0 0.0 0.0 0.0"
  },
  {
    "a": "5 18",
    "b": "4 6 0 0",
    "want": "2.0 3.0 0.0 0.0"
  },
  {
    "a": "40 40",
    "b": "3 2 1 4",
    "want": "3.0 2.0 1.0 4.0"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'corner-radii '+what);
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
  await doIt('pin');
await sample(1);
await doIt('swap');
same(await result(), cases[0].want, 'restored comparison');
same(await part.locator('[data-memory]').inputValue().catch(()=>part.locator('[data-memory]').textContent()),cases[1].want,'exchanged comparison');
}
