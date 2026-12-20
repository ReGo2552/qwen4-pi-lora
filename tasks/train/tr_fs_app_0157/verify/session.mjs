export async function run(page,{expect,viewport}) {
  const [a,ra]=["1 2\n2 4\n3 5", ["slope:3/2", "offset:2/3"]],[b,rb]=["0 2\n2 0", ["slope:-1/1", "offset:2/1"]],[c,rc]=["4 1\n4 5", ["undefined"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"1 2\n2 4\n3 5": "растёт", "0 2\n2 0": "убывает", "4 1\n4 5": "нет", "1 -3\n2 -3": "ровно"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/rule-fit",page.url()).href,{data:{text,base}});
    expect.equal(rep.status(),200,"other editor accepted");
  }
  await chk("#status","Ready");
  await post(a);
  await check(a,ra,1);
  await page.reload();
  await chk("#status","Ready");
  await check(a,ra,1);
  await post(b);await check(b,rb,2);await post(c);await check(c,rc,3);await click("prev");await check(b,rb,2);await click("prev");await check(a,ra,1);await click("latest");await check(c,rc,3);
  const side=await page.locator("main").evaluate(el=>{
    const [one,two]=Array.from(el.children,n=>n.getBoundingClientRect());
    return Math.abs(one.top-two.top)<2;
  });
  expect.equal(side,viewport.width>620,"two columns only on desktop");
  expect.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),"no horizontal scrolling");
}
