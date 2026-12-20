export async function run(page,{expect,viewport}) {
  const [a,ra]=["dip jade\nstroke 2\nstroke 3\nstroke 3", ["jade:2/0", "jade:3/0", "jade:1/2"]],[b,rb]=["stroke 4\ndip a\nwipe\nstroke 2", ["dry:0/4", "dry:0/2"]],[c,rc]=["dip red\nstroke 9\nstroke 1", ["red:6/3", "dry:0/1"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"dip jade\nstroke 2\nstroke 3\nstroke 3": "2", "stroke 4\ndip a\nwipe\nstroke 2": "6", "dip red\nstroke 9\nstroke 1": "4"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/cast-strokes",page.url()).href,{data:{text,base}});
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
