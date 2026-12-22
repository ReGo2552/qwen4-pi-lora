const cases = [
  {
    "a": "0,0 0,4 4,4 4,0 / 1,1 2,1 2,2 1,2",
    "b": "2",
    "want": "60.0"
  },
  {
    "a": "0,0 2,0 0,3",
    "b": "1",
    "want": "3.0"
  },
  {
    "a": "1,1 1,3 4,3 4,1",
    "b": "0.5",
    "want": "1.5"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'survey-polygon '+what);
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
  await part.locator('[data-x]').fill('2');await part.locator('[data-y]').fill('4');await doIt('append');
same((await inputA.inputValue()).split('/')[0].trim().endsWith('2,4'),true,'point appended');
same((await inputA.inputValue()).split('/')[1].trim(),cases[0].a.split('/')[1].trim(),'hole untouched');
await doIt('remove');same((await inputA.inputValue()).split('/')[0].trim(),cases[0].a.split('/')[0].trim(),'remove only new vertex');
}
