const cases = [
  {
    "a": "0,0",
    "b": "C:1,2,3,4 S:4,1,6,4 L:-3,1 S:2,2,4,0",
    "want": "5,6 -3,1"
  },
  {
    "a": "4,3",
    "b": "S:1,0,2,2 S:3,2,5,3",
    "want": "4,3 3,4"
  },
  {
    "a": "0,0",
    "b": "L:1,1",
    "want": "-"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'smooth-handles '+what);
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
  same(await part.locator('circle').count(),2,'one marker per S');
await doIt('next');same(await part.locator('[data-choice]').textContent(),'-3,1','second control point');
same(await part.locator('[data-do="next"]').isDisabled(),true,'no wrap');same(await part.locator('[data-selected="true"]').count(),1,'one selected');
}
