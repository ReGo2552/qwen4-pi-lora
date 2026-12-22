const cases = [
  {
    "a": "100 10 20 400",
    "b": "90:30:center 290:20:end 398:4:start",
    "want": "60.0 230.0 300.0"
  },
  {
    "a": "80 5 5 80",
    "b": "70:9:start",
    "want": "0.0"
  },
  {
    "a": "50 0 10 160",
    "b": "5:10:end 90:20:center",
    "want": "0.0 80.0"
  },
  {
    "a": "120 10 20 500",
    "b": "150:30:start",
    "want": "140.0"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'scroll-snap '+what);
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
  const links=part.locator('a');await links.nth(0).click();await links.nth(1).click();
await page.waitForFunction(()=>location.hash.endsWith('-2'));
same(await result(),cases[1].want,'permalink specimen');
await page.evaluate(()=>history.back());await page.waitForFunction(()=>location.hash.endsWith('-1'));
same(await result(),cases[0].want,'history restoration');
}
