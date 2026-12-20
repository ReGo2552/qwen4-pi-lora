export async function run(page,{expect,viewport}) {
  const [a,ra]=["B default plain\nB en hello\nA default open\n? en", ["A:open", "B:hello"]],[b,rb]=["X fr blanc\nX fr vert\nY de neu\n? it fr", ["X:vert"]],[c,rc]=["Q en label\n? de", []];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"B default plain\nB en hello\nA default open\n? en": "2", "X fr blanc\nX fr vert\nY de neu\n? it fr": "1", "Q en label\n? de": "0"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/tour-voices",page.url()).href,{data:{text,base}});
    expect.equal(rep.status(),200,"other editor accepted");
  }
  await chk("#status","Ready");
  await post(a);
  await check(a,ra,1);
  await page.reload();
  await chk("#status","Ready");
  await check(a,ra,1);
  await post(b);await check(b,rb,2);await click("undo");await chk("#status","Restored");await check(a,ra,3);await click("undo");await chk("#revision","4");await chk("#source","");
  const side=await page.locator("main").evaluate(el=>{
    const [one,two]=Array.from(el.children,n=>n.getBoundingClientRect());
    return Math.abs(one.top-two.top)<2;
  });
  expect.equal(side,viewport.width>620,"two columns only on desktop");
  expect.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),"no horizontal scrolling");
}
