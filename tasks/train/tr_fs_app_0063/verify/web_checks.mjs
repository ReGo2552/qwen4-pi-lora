export async function run(page,{expect}) {
  const ferr=page.locator('proof-plate[data-id="fern"]'),moss=page.locator('proof-plate[data-id="moss"]');
  await ferr.locator("#show").waitFor();
  expect.ok(await ferr.evaluate(el=>el.shadowRoot.querySelector("#quality")!==null),"real open shadow root");
  expect.ok(await moss.evaluate(el=>el.shadowRoot.querySelector("#quality")!==null),"second real open shadow root");
  let requests=0;
  page.on("request",r=>{if(new URL(r.url()).pathname.startsWith("/api/plates/"))requests++});
  await page.evaluate(()=>{
    document.querySelector("#rack").addEventListener("proof-preview",e=>{
      window.lastProofEvent={composed:e.composed,origin:e.composedPath()[0].id,quality:e.detail.quality};
    });
  });
  await moss.locator("#quality").selectOption("fine");
  expect.equal(requests,0,"selecting quality alone does not fetch");
  for (const [component,id,quality,caption] of [[moss,"moss","fine","Moss / fine"],[ferr,"fern","rough","Fern / rough"],[moss,"moss","fine","Moss / fine"]]){
    const requested=page.waitForRequest(r=>new URL(r.url()).pathname==="/api/plates/"+id);
    await component.locator("#show").click();
    expect.equal(new URL((await requested).url()).searchParams.get("quality"),quality,"request carries this shadow selector");
    await page.waitForFunction(value=>document.querySelector("#sample-text").value===value,caption);
    const ev=await page.evaluate(()=>window.lastProofEvent);
    expect.ok(ev.composed&&ev.origin==="show"&&ev.quality===quality,"composed event from actual inner button");
  }
  expect.equal(requests,3,"exactly one request per click");
  expect.equal(await moss.locator("#quality").inputValue(),"fine","the two choices remain independent");
}
