const cases = [
  {
    "a": "option:a group:red option:b option:b group:blue option:c",
    "b": "c b a / blue",
    "want": "a,b,b"
  },
  {
    "a": "disabled:a option:b",
    "b": "a /",
    "want": "-"
  },
  {
    "a": "group:n option:cat group:m option:cat",
    "b": "cat / n",
    "want": "cat"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'option-groups '+what);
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
