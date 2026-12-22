const cases = [
  {
    "a": "f:off g:on",
    "b": "a:f:first:on b:f:later:on c:g:body:off d:h:body:on",
    "want": "a d"
  },
  {
    "a": "q:off",
    "b": "k:q:first:off x:q:body:on",
    "want": "-"
  },
  {
    "a": "f:on",
    "b": "z:f:later:on",
    "want": "z"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'fieldset-mask '+what);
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
  same(await part.locator('[data-control="a"]').isDisabled(),false,'first legend exempt');
same(await part.locator('[data-control="b"]').isDisabled(),true,'later legend not exempt');
await part.locator('[data-bank="f"]').uncheck();same(await part.locator('[data-control="b"]').isDisabled(),false,'group toggled');
same(await part.locator('[data-control="c"]').isDisabled(),true,'individual disabled flag survived');
}
