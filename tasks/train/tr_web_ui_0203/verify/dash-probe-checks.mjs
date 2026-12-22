const cases = [
  {
    "a": "3 2",
    "b": "0 2 3 4 5 -1",
    "want": "##..#."
  },
  {
    "a": "2 1 3",
    "b": "0 6 8 9 12",
    "want": "#.#.#"
  },
  {
    "a": "2",
    "b": "-1 0 1 2 3 4",
    "want": ".##..#"
  },
  {
    "a": "1 1",
    "b": "1 2 3 4",
    "want": ".#.#"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'dash-probe '+what);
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
  await doIt('store');await sample(1);
await part.locator('[data-pocket]').selectOption('R');await doIt('store');
await page.reload();await part.locator('[data-pocket]').selectOption('R');
await doIt('restore');same(await result(),cases[1].want,'restored R after reload');
await part.locator('[data-pocket]').selectOption('L');await doIt('restore');
same(await result(),cases[0].want,'restored independent L');
}
