export async function run(page,{expect,viewport}) {
  const [a,ra]=["A touch\nB release\nA set 8", ["A:8"]],[b,rb]=["A touch\nB touch\nB set 1\nA release\nB touch\nB set 0", ["B:0"]],[c,rc]=["A touch\nA set 101\nA set 50\nA set 50", ["A:50", "A:50"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"A touch\nB release\nA set 8": "1", "A touch\nB touch\nB set 1\nA release\nB touch\nB set 0": "1", "A touch\nA set 101\nA set 50\nA set 50": "1"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/studio-fader",page.url()).href,{data:{text,base}});
    expect.equal(rep.status(),200,"other editor accepted");
  }
  await chk("#status","Ready");
  await post(a);
  await check(a,ra,1);
  await page.reload();
  await chk("#status","Ready");
  await check(a,ra,1);
  await draft.fill(b);await click("try");await chk("#status","Preview");await check(b,rb,1);await click("revert");await chk("#status","Ready");await check(a,ra,1);
  const side=await page.locator("main").evaluate(el=>{
    const [one,two]=Array.from(el.children,n=>n.getBoundingClientRect());
    return Math.abs(one.top-two.top)<2;
  });
  expect.equal(side,viewport.width>620,"two columns only on desktop");
  expect.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),"no horizontal scrolling");
}
