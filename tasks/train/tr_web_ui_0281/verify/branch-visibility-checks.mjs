const cases = [
  {
    "a": "page:0:keep menu:1:skip link:2:keep ad:1:prune sub:2:keep",
    "b": "page",
    "want": "page/link"
  },
  {
    "a": "root:0:keep a:1:keep x:2:keep b:1:keep",
    "b": "a",
    "want": "a/x"
  },
  {
    "a": "x:0:prune h:1:keep",
    "b": "x",
    "want": "-"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'branch-visibility '+what);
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
  await part.locator('[data-root]').selectOption('link');same(await inputB.inputValue(),'link','subtree selected');
same((await part.locator('[data-crumb]').allTextContents()).join('/'),'page/menu/link','skip parent retained as breadcrumb');
await part.locator('[data-crumb="menu"]').click();same(await result(),'link','breadcrumb follows branch');
}
