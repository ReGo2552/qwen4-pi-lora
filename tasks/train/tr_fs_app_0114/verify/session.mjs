export async function run(page,{expect,viewport}) {
  const [a,ra]=["red 1\nblue 1\nblue 2", ["red:1", "blue:2"]],[b,rb]=["a 2\nb 1\na 1", ["a:2", "b:0", "a:0"]],[c,rc]=["r 2\nr 1", ["r:3"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"red 1\nblue 1\nblue 2": "3", "a 2\nb 1\na 1": "2", "r 2\nr 1": "3"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/dye-run",page.url()).href,{data:{text,base}});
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
