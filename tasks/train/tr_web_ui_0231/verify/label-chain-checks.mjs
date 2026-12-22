const cases = [
  {
    "a": "A=@B,C B=North_hall C=@B,B",
    "b": "A C",
    "want": "North hall North hall North hall/North hall North hall"
  },
  {
    "a": "x=@y,z y=@x z=Bell",
    "b": "x y T",
    "want": "Bell/Bell/-"
  },
  {
    "a": "a=@none b=ok",
    "b": "a b",
    "want": "-/ok"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'label-chain '+what);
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
