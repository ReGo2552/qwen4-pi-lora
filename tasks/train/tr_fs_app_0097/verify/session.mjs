export async function run(page,{expect,viewport}) {
  const [a,ra]=["80 +\n80 -\n70 +", ["80:1/1/1", "70:2/1/0"]],[b,rb]=["90 -\n85 -\n50 +\n50 +", ["90:0/1/2", "85:0/2/2", "50:2/2/0"]],[c,rc]=["7 +\n7 +", ["7:2/0/0"]];
  const draft=page.locator("#draft");
  const click=id=>page.locator("#"+id).click();
  async function chk(selector,value) {
    await page.waitForFunction(([key,val])=>document.querySelector(key)?.textContent===val,[selector,value]);
  }
  async function check(source,rows,revision) {
    await chk("#source",source);
    await chk("#insight",{"80 +\n80 -\n70 +": "-", "90 -\n85 -\n50 +\n50 +": "-", "7 +\n7 +": "7", "111 +\n20 ?": "-"}[source]);
    await chk("#revision",String(revision));
    expect.equal(JSON.stringify(await page.locator("#rows li").allTextContents()),JSON.stringify(rows),"the public list reflects the server result");
  }
  async function post(text) {
    await draft.fill(text);
    const received=page.waitForResponse(r=>r.request().method()==="POST");
    await click("submit");await received;
  }
  async function remote(text,base) {
    const rep=await page.request.post(new URL("/api/sorter-cutoffs",page.url()).href,{data:{text,base}});
    expect.equal(rep.status(),200,"other editor accepted");
  }
  await chk("#status","Ready");
  await post(a);
  await check(a,ra,1);
  await page.reload();
  await chk("#status","Ready");
  await check(a,ra,1);
  await post(b);await chk("#source",a+"\n"+b);await chk("#revision","2");expect.equal(await draft.inputValue(),"","accepted append clears input");
  const side=await page.locator("main").evaluate(el=>{
    const [one,two]=Array.from(el.children,n=>n.getBoundingClientRect());
    return Math.abs(one.top-two.top)<2;
  });
  expect.equal(side,viewport.width>620,"two columns only on desktop");
  expect.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),"no horizontal scrolling");
}
