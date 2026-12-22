const cases = [
  {
    "a": "720 576",
    "b": "16:15 300",
    "want": "400x300"
  },
  {
    "a": "5 4",
    "b": "1:1 4",
    "want": "6x4"
  },
  {
    "a": "12 9",
    "b": "1:1 6",
    "want": "8x6"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'pixel-aspect '+what);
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
  const nodes=part.getByRole('option');await nodes.first().focus();
await nodes.first().press('ArrowDown');same(await result(),cases[0].want,'focus does not apply');
await nodes.nth(1).press('Enter');same(await result(),cases[1].want,'commit focused choice');
}
