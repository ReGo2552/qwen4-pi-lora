export async function run(page,{expect,viewport}) {
  const [a,ra]=["6\nmark a 2 L\nmark b 2 R\nins 2 3\ncut 3 6", ["a:2:L", "b:3:R", "len:6"]],[b,rb]=["8\nmark m 6 R\nmark n 8 L\ncut 2 6\nins 2 1", ["m:3:R", "n:5:L", "len:5"]],[c,rc]=["3\nmark x 1 L\nmark y 2 R\ncut 0 3", ["x:0:L", "y:0:R", "len:0"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"6\nmark a 2 L\nmark b 2 R\nins 2 3\ncut 3 6": "0", "8\nmark m 6 R\nmark n 8 L\ncut 2 6\nins 2 1": "0", "3\nmark x 1 L\nmark y 2 R\ncut 0 3": "1"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/galley-anchors",page.url()).href,{data:{text,base}});
    expect.equal(rep.status(),200,"other editor accepted");
  }
  await chk("#status","Ready");
  await post(a);
  await check(a,ra,1);
  await page.reload();
  await chk("#status","Ready");
  await check(a,ra,1);
  await click("watch");await chk("#status","Watching");await remote(b,1);await chk("#status","Received");await check(b,rb,2);
  const side=await page.locator("main").evaluate(el=>{
    const [one,two]=Array.from(el.children,n=>n.getBoundingClientRect());
    return Math.abs(one.top-two.top)<2;
  });
  expect.equal(side,viewport.width>620,"two columns only on desktop");
  expect.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),"no horizontal scrolling");
}
