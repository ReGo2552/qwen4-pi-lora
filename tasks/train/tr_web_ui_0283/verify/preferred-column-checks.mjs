const cases = [
  {
    "a": "abcdef/x/abcdef",
    "b": "5 D D",
    "want": "1:1 2:5"
  },
  {
    "a": "abcd//zzzz",
    "b": "3 D R D",
    "want": "1:0 1:0 2:0"
  },
  {
    "a": "aa/bb",
    "b": "0 R D L U",
    "want": "0:1 1:1 1:0 0:0"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'preferred-column '+what);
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
  const pad=part.locator('[data-do="pad"]');await pad.focus();await pad.press('Home');await pad.press('ArrowDown');await pad.press('ArrowDown');
same(await inputB.inputValue(),'5 D D','local key capture');same(await part.locator('[data-position]').textContent(),'2:5','sticky goal across short line');
await inputA.focus();await inputA.press('ArrowDown');same(await inputB.inputValue(),'5 D D','no global key trap');
}
