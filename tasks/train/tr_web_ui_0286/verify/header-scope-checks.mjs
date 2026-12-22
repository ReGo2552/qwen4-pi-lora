const cases = [
  {
    "a": "rg:Morning:r0,r1 c:Width:c0 r:Desk:r1 cg:Size:c0,c1",
    "b": "r1/c0 r0/c1 r1/c0>Width,Width,Desk",
    "want": "Morning+Width+Desk+Size Morning+Size Width+Desk"
  },
  {
    "a": "c:Mark:c0 rg:North:a,b",
    "b": "a/c0>unknown a/c0> b/c0",
    "want": "- - Mark+North"
  },
  {
    "a": "r:Name:r0 c:Value:v1",
    "b": "r0/v1>Value,Name",
    "want": "Value+Name"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'header-scope '+what);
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
  const ths=part.locator('table th'),tds=part.locator('table td');
same(await ths.evaluateAll(nodes=>nodes.map(n=>n.scope+':'+n.id).join('/')),'rowgroup:Morning/col:Width/row:Desk/colgroup:Size','real native scoped header IDs');
same(await tds.evaluateAll(nodes=>nodes.map(n=>n.getAttribute('headers')).join('|')),'Morning Width Desk Size|Morning Size|Width Desk','explicit ordered references');
await tds.nth(2).getByRole('button').click();same(await inputB.inputValue(),'r1/c0>Width,Width,Desk','original single-cell query');
same(await tds.first().getAttribute('headers'),'Width Desk','deduplicated headers still resolve');
await doIt('all');same(await tds.count(),3,'all queries restored');
}
