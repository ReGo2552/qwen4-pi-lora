export async function run(page, {expect}) {
  const checks=[[{"station": "west"}, ["mist", "rain", "mist"]], [{"station": "east"}, ["sun", "fog"]], [{"station": "missing"}, []]];
  for (const [fields,expected] of checks) {
    for (const [key,value] of Object.entries(fields)) await page.locator('#'+key).fill(String(value));
    await page.locator('#run').click();
    await page.waitForFunction(rows => {
       const actual=[...document.querySelectorAll('#results li')].map(e=>e.textContent);
       return document.querySelector('#status').textContent===String(rows.length) && JSON.stringify(actual)===JSON.stringify(rows);
    },expected,{timeout:3500});
    expect.equal(JSON.stringify(await page.locator('#results li').allTextContents()),JSON.stringify(expected),'rendered result for '+JSON.stringify(fields));
  }
  // Hold a real, local SSE response open until its first event is visible.
  // This checks progressive updates rather than a preassembled list at EOF.
  const http=await import("node:http");
  let pending;
  const local=http.createServer((req,res)=>{
    pending=res;
    res.writeHead(200,{"Content-Type":"text/event-stream","Access-Control-Allow-Origin":"*","Cache-Control":"no-store"});
    res.write('event: revision\ndata: "new reading"\n\n');
  });
  await new Promise((ok,fail)=>{local.once('error',fail);local.listen(0,'127.0.0.1',ok)});
  const route=async match=>match.fulfill({status:307,headers:{Location:'http://127.0.0.1:'+local.address().port+'/gated'}});
  try {
    await page.route('**/events/observations?*',route);
    await page.locator('#station').fill('east');
    await page.locator('#run').click();
    await page.waitForFunction(()=>document.querySelector('#results li')?.textContent==='new reading',undefined,{timeout:3500});
    expect.equal(await page.locator('#results li').first().textContent(),'new reading','visible while HTTP stream is still open');
    pending.end('event: done\ndata: {}\n\n');
    await page.waitForFunction(()=>document.querySelector('#status').textContent==='1');
  } finally {
    await page.unroute('**/events/observations?*',route);
    if(pending&&!pending.writableEnded) pending.end();
    local.closeAllConnections();
    await new Promise(ok=>local.close(ok));
  }

}
