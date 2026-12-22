const cases = [
  {
    "a": "AA./AB./...",
    "b": "H:0:1",
    "want": "AA./AB./..."
  },
  {
    "a": "AA./A../...",
    "b": "H:1:0",
    "want": "AA./.A./..."
  },
  {
    "a": ".B./.BB/...",
    "b": "V:0:1",
    "want": ".BB/.B./..."
  },
  {
    "a": "XX./...",
    "b": "V:2:7",
    "want": "XX./..."
  },
  {
    "a": "..XX/..X./....",
    "b": "H:0:2",
    "want": "..XX/...X/...."
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'stepping-hole '+what);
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
  await sample(2);
  const plot=page.locator('#projection');
  const points=plot.locator('svg [data-legend]');
  const wanted=[
  [
    1,
    0,
    "B"
  ],
  [
    2,
    0,
    "B"
  ],
  [
    1,
    1,
    "B"
  ]
];
  const actual=await points.evaluateAll(xs=>xs.map(el=>[Number(el.dataset.x),Number(el.dataset.y),el.dataset.legend]));
  same(JSON.stringify(actual),JSON.stringify(wanted),'domain plot projects the right points');
  const visible=await points.evaluateAll(nodes=>nodes.map(el=>{
    const mark=el.firstElementChild, box=mark.getBoundingClientRect();
    return [box.x+box.width/2,box.y+box.height/2,box.width,box.height,getComputedStyle(mark).visibility];
  }));
  for(let i=0;i<wanted.length;i++){
    expect.ok(visible[i][2]>0 && visible[i][3]>0 && visible[i][4]==='visible','marker has visible geometry');
    for(let j=0;j<i;j++)for(let axis=0;axis<2;axis++){
      const expected=wanted[i][axis]-wanted[j][axis];
      const pixels=(visible[i][axis]-visible[j][axis])*(axis===1?1:1);
      expect.ok(expected===0?Math.abs(pixels)<1:expected*pixels>0,'marker coordinates match actual screen order');
    }
  }
  if(wanted.length){
    await points.first().focus();
    await points.first().press('End');
    same(await points.last().getAttribute('aria-pressed'),'true','selected last point');
    same(await plot.locator('output').textContent(),wanted.at(-1)[2]+' @ '+wanted.at(-1)[0]+','+wanted.at(-1)[1],'trace label');
  }
  await sample(0);
  const nodes=part.getByRole('option');await nodes.first().focus();
await nodes.first().press('ArrowDown');same(await result(),cases[0].want,'focus does not apply');
await nodes.nth(1).press('Enter');same(await result(),cases[1].want,'commit focused choice');
}
