const cases = [
  {
    "a": "1:1 2:1 5:-1 6:-1",
    "b": "nonzero 0 1 2 5 6",
    "want": "01110"
  },
  {
    "a": "1:1 2:1 5:-1 6:-1",
    "b": "evenodd 0 1 2 5 6",
    "want": "01010"
  },
  {
    "a": "3:1 3:-1",
    "b": "nonzero 2 3 4",
    "want": "000"
  },
  {
    "a": "0:-1 4:1",
    "b": "nonzero -1 0 4",
    "want": "010"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'winding-strip '+what);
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
  await doIt('imprint'); await sample(0);await doIt('check');
same(await part.locator('[data-match]').textContent(),'equal','value-based comparison');
same(await part.locator('[data-source]').textContent(),cases[0].a+'\n'+cases[0].b,'imprint has source');
}
