export async function run(page,{expect}) {
  await page.waitForFunction(()=>document.querySelector("#scan")!==null);
  const workers=page.workers();
  expect.equal(workers.length,1,"a dedicated worker exists");
  expect.equal(new URL(workers[0].url()).pathname,"/scan-worker.js","worker source");
  // Observe the actual message on the platform API without replacing its behavior.
  await page.evaluate(()=>{
    const real=Worker.prototype.postMessage;
    window.sentSamples=[];
    Worker.prototype.postMessage=function(message,transfer){
      const size=message.sample.byteLength;
      real.call(this,message,transfer);
      window.sentSamples.push([size,message.sample.byteLength,transfer.length]);
    };
  });
  const result=async()=>await page.locator("output").evaluateAll(nodes=>nodes.map(el=>el.value).join(","));
  for (const [edition,want] of [["binder","1,1,1,no"],["desk","1,1,0,yes"]]){
    await page.locator("#edition").selectOption(edition);
    const requested=page.waitForRequest(r=>new URL(r.url()).pathname==="/api/proof-copy");
    await page.locator("#scan button").click();
    expect.equal(new URL((await requested).url()).searchParams.get("edition"),edition,"requested proof edition");
    await page.waitForFunction(w=>[...document.querySelectorAll("output")].map(el=>el.value).join(",")===w,want);
    expect.equal(await result(),want,"full report reflects original line separators");
  }
  expect.equal(JSON.stringify(await page.evaluate(()=>window.sentSamples)),JSON.stringify([[16,0,1],[14,0,1]]),"each actual byte buffer is transferred");
}
