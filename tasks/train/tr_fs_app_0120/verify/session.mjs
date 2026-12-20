export async function run(page,{expect,viewport}) {
  const [a,ra]=["red\nred oak\nred ash", ["red *", "red oak", "red ash"]],[b,rb]=["A B\nA B", ["A B *", "A B *"]],[c,rc]=["alpha beta\nalphabet", ["alpha", "alphabet"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"red\nred oak\nred ash": "1", "A B\nA B": "2", "alpha beta\nalphabet": "0"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/chalk-tabs",page.url()).href,{data:{text,base}});
    expect.equal(rep.status(),200,"other editor accepted");
  }
  await chk("#status","Ready");
  await post(a);
  await check(a,ra,1);
  await page.reload();
  await chk("#status","Ready");
  await check(a,ra,1);
  await post(a);await chk("#status","Published");await check(a,ra,1);await post(b);await check(b,rb,2);
  const side=await page.locator("main").evaluate(el=>{
    const [one,two]=Array.from(el.children,n=>n.getBoundingClientRect());
    return Math.abs(one.top-two.top)<2;
  });
  expect.equal(side,viewport.width>620,"two columns only on desktop");
  expect.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),"no horizontal scrolling");
}
