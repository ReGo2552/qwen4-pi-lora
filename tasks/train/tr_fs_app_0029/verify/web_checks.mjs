export async function run(page,{expect}) {
  for (const [mode,number,want] of [["value","0","value:0"],["null","0","null"],["value","7","value:7"],["omitted","7","omitted"]]){
    await page.locator("#mode").selectOption(mode); await page.locator("#gauge").fill(number);
    const sent=page.waitForRequest(r=>r.method()==="POST"&&new URL(r.url()).pathname==="/api/edition");
    await page.locator("#edition button").click(); const body=(await sent).postDataJSON();
    expect.equal(Object.hasOwn(body,"gauge"),mode!=="omitted","omitted key really absent");
    if (mode!=="omitted") expect.equal(body.gauge,mode==="null"?null:Number(number),"wire preserves null and zero");
    await page.waitForFunction(w=>document.querySelector("#stored").value===w,want);
    await page.reload();await page.waitForFunction(w=>document.querySelector("#stored").value===w,want);
    expect.equal(await page.locator("#stored").textContent(),want,"GET after reload");
  }
}
