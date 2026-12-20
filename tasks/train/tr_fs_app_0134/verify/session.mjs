export async function run(page,{expect,viewport}) {
  const [a,ra]=["A 8\nB 5\nA 11\nA 2", ["A=5", "B=0"]],[b,rb]=["X 0\nX 4\nX 4", ["X=4"]],[c,rc]=["Q 9\nQ 0\nQ 1", ["Q=1"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"A 8\nB 5\nA 11\nA 2": "5", "X 0\nX 4\nX 4": "4", "Q 9\nQ 0\nQ 1": "1"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/booth-dials",page.url()).href,{data:{text,base}});
    expect.equal(rep.status(),200,"other editor accepted");
  }
  await chk("#status","Ready");
  await post(a);
  await check(a,ra,1);
  await page.reload();
  await chk("#status","Ready");
  await check(a,ra,1);
  await page.locator("#lane").selectOption("ash");await chk("#revision","0");await post(b);await check(b,rb,1);await page.locator("#lane").selectOption("oak");await check(a,ra,1);
  const side=await page.locator("main").evaluate(el=>{
    const [one,two]=Array.from(el.children,n=>n.getBoundingClientRect());
    return Math.abs(one.top-two.top)<2;
  });
  expect.equal(side,viewport.width>620,"two columns only on desktop");
  expect.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),"no horizontal scrolling");
}
