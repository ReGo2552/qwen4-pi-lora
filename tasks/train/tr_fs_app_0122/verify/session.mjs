export async function run(page,{expect,viewport}) {
  const [a,ra]=["выдать x red\nвыдать x blue", ["blue:1"]],[b,rb]=["выдать A z\nвыдать B a\nснять A\nвыдать C z", ["z:1", "a:1"]],[c,rc]=["снять X", []];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"выдать x red\nвыдать x blue": "1", "выдать A z\nвыдать B a\nснять A\nвыдать C z": "2", "снять X": "0"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/ticket-colorways",page.url()).href,{data:{text,base}});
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
