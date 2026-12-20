export async function run(page,{expect}) {
  for(const [text,code,mode] of [["  edge\n",200,"shown"],[" \n ",204,"blank"],["0",200,"shown"]]){
    await page.locator("#source").fill(text);const response=page.waitForResponse(r=>new URL(r.url()).pathname==="/api/projection");
    await page.locator("#preview button").click();
    expect.equal((await response).status(),code,"HTTP status");
    await page.waitForFunction(([m,v])=>document.querySelector("#state").value===m&&document.querySelector("#result").textContent===v,[mode,code===204?"":text]);
    expect.equal(await page.locator("#result").textContent(),code===204?"":text,"correct new display");
  }
}
