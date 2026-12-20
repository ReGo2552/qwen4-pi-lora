export async function run(page,{expect,viewport}) {
  const [a,ra]=["3 7\n7 6 3 7", ["1:high", "3:low", "4:high"]],[b,rb]=["0 2\n1 1 4 3", ["3:high"]],[c,rc]=["-2 -1\n-1 -2", ["1:high", "2:low"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"3 7\n7 6 3 7": "2", "0 2\n1 1 4 3": "-", "-2 -1\n-1 -2": "1"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/press-springs",page.url()).href,{data:{text,base}});
    expect.equal(rep.status(),200,"other editor accepted");
  }
  await chk("#status","Ready");
  await post(a);
  await check(a,ra,1);
  await page.reload();
  await chk("#status","Ready");
  await check(a,ra,1);
  await remote(b,1);await draft.fill(c);await click("submit");await chk("#status","Conflict");expect.equal(await draft.inputValue(),c,"conflict retains pending text");await chk("#source",b);await click("submit");await check(c,rc,3);
  const side=await page.locator("main").evaluate(el=>{
    const [one,two]=Array.from(el.children,n=>n.getBoundingClientRect());
    return Math.abs(one.top-two.top)<2;
  });
  expect.equal(side,viewport.width>620,"two columns only on desktop");
  expect.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),"no horizontal scrolling");
}
