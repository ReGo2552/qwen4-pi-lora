const cases = [
  {
    "a": "intro:x route:x notes:- tools:-",
    "b": "open:intro open:notes open:tools open:route",
    "want": "route notes tools"
  },
  {
    "a": "a:g b:g c:h",
    "b": "open:no open:c open:a toggle:b close:c",
    "want": "b"
  },
  {
    "a": "k:- j:-",
    "b": "open:k open:k toggle:k open:j",
    "want": "j"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'disclosure-banks '+what);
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
  await part.locator('[data-panel="intro"] summary').click();same(await result(),'intro notes tools','only peer closes');
same(await part.locator('[data-panel="route"]').evaluate(el=>el.open),false,'peer details updated');
same(await inputB.inputValue(),cases[0].b+' open:intro','exactly one appended operation');
}
