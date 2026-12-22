const cases = [
  {
    "a": "A:0:1 B:1:2 / C:1:2 / D:1:1",
    "b": "0:2 1:0 1:2 2:0 2:1",
    "want": "B A C A D"
  },
  {
    "a": "X:2:2 / Y:1:1",
    "b": "1:1 1:2 2:0",
    "want": "X Y -"
  },
  {
    "a": "K:1:1",
    "b": "0:0 0:2",
    "want": "K -"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'table-span-map '+what);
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
  await part.locator('[data-row]').fill('2');await part.locator('[data-col]').fill('1');await doIt('probe');
same(await inputB.inputValue(),'2:1','new single probe');same(await result(),'D','span-aware probe');
await part.locator('[data-append]').check();await part.locator('[data-col]').fill('0');await doIt('probe');
same(await result(),'D A','second query appended');await part.locator('[data-col]').fill('-1');
same(await part.locator('[data-do="probe"]').isDisabled(),true,'invalid coordinate');
}
