const cases = [
  {
    "a": "wide:4,0,0,4 small:1,1,2,2",
    "b": "1,1 0,4 7,7",
    "want": "wide wide background"
  },
  {
    "a": "left:0,0,3,3 right:3,0,6,3",
    "b": "3,2 5,2",
    "want": "left right"
  },
  {
    "a": "flip:1,5,0,3",
    "b": "0,3",
    "want": "flip"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'map-hit-order '+what);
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
  await part.locator('[data-centre="small"]').click();same(await inputB.inputValue(),'2,2','integer centre picker');
same(await result(),'wide','first overlapping region wins');const sv=part.locator('svg');
const xy=await sv.evaluate(el=>{const p=new DOMPoint(3,3).matrixTransform(el.getScreenCTM());return [p.x,p.y];});
await page.mouse.click(...xy);same(await inputB.inputValue(),'3,3','pointer uses SVG coordinates');
}
