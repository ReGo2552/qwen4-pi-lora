const cases = [
  {
    "a": "a a",
    "b": "when:a>b when:a>c tick cancel:c tick tick",
    "want": "a,a/b,b/-"
  },
  {
    "a": "seed",
    "b": "when:seed>x when:seed>y tick tick",
    "want": "seed/x,y"
  },
  {
    "a": "blue red blue",
    "b": "cancel:blue tick tick",
    "want": "red/-"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'frame-cohort '+what);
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
  await doIt('save0');await sample(1);await doIt('save1');await doIt('exchange');
await doIt('use0');same(await result(),cases[1].want,'moved B to A');
await doIt('use1');same(await result(),cases[0].want,'preserved former A');
}
