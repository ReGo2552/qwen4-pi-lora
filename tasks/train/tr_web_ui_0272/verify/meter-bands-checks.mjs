const cases = [
  {
    "a": "0 3 6 10 2",
    "b": "-4 3 6 7 11",
    "want": "0:good 3:warn 6:warn 7:bad 10:bad"
  },
  {
    "a": "0 3 6 10 6",
    "b": "0 3 7",
    "want": "0:warn 3:good 7:warn"
  },
  {
    "a": "0 3 6 10 9",
    "b": "0 6 10",
    "want": "0:bad 6:warn 10:good"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'meter-bands '+what);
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
  const meters=part.locator('meter'),labels=part.locator('[data-meters] output');
same(await meters.count(),5,'one native meter per sample');
same(JSON.stringify(await meters.nth(4).evaluate(el=>[el.min,el.low,el.high,el.max,el.optimum,el.value])),JSON.stringify([0,3,6,10,2,10]),'visible meter has numeric bounds and clamp');
same(await labels.allTextContents().then(x=>x.join(' ')),'good warn warn bad bad','class labels on meters');
await part.getByRole('button',{name:'Inspect -4',exact:true}).click();
same(await inputB.inputValue(),'-4','original probe preserved');same(await meters.count(),1,'one selected probe');
await doIt('reset');same(await meters.count(),5,'reset generated the full meter list');
}
