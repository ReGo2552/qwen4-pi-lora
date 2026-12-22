const cases = [
  {
    "a": "pane:size:90:60 pane:inline:40:20",
    "b": "pane:w pane:h *:h",
    "want": "40 60 60"
  },
  {
    "a": "a:none:2:5 b:inline:4:7",
    "b": "a:w b:h b:w",
    "want": "- - 4"
  },
  {
    "a": "a:size:20:30 x:size:60:70",
    "b": "*:w a:h",
    "want": "60 30"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'container-axis '+what);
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
  await doIt('add');await sample(1); await doIt('add');
await part.locator('[data-entries]').selectOption('0');
await doIt('discard');await sample(0); await doIt('recall');
same(await result(),cases[1].want,'remaining journal entry');
}
