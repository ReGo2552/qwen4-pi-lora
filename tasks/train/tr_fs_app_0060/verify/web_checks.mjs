export async function run(page,{expect}) {
  await page.evaluate(()=>{
    const revoke=URL.revokeObjectURL.bind(URL);window.revoked=[];
    URL.revokeObjectURL=url=>{const img=document.querySelector("#proof");window.revoked.push({url,loaded:img.complete&&img.naturalWidth===24,active:img.currentSrc});revoke(url)};
  });
  const button=page.locator("#render");
  let previous=null;
  for(const [tone,ink] of [["lake","#29888b"],["plum","#7d4561"],["lake","#29888b"]]){
    await page.locator("#tone").selectOption(tone);
    const request=page.waitForRequest(r=>new URL(r.url()).pathname==="/api/card.svg");
    await button.click();expect.equal(new URL((await request).url()).searchParams.get("tone"),tone,"selected ink");
    await page.waitForFunction(old=>{const img=document.querySelector("#proof");return img.complete&&img.naturalWidth===24&&img.currentSrc.startsWith("blob:")&&img.currentSrc!==old&&!document.querySelector("#render").disabled},previous);
    const record=await page.evaluate(async()=>{const img=document.querySelector("#proof");const text=await (await fetch(img.currentSrc)).text();return {url:img.currentSrc,ink:new DOMParser().parseFromString(text,"image/svg+xml").querySelector("rect").getAttribute("fill"),revoked:window.revoked}});
    expect.equal(record.ink,ink,"currently readable Blob represents this response");
    if(previous!==null) expect.ok(record.revoked.some(e=>e.url===previous&&e.active===record.url&&e.loaded),"release only after replacement");
    expect.ok(!record.revoked.some(e=>e.url===record.url),"active URL retained");previous=record.url;
  }
}
