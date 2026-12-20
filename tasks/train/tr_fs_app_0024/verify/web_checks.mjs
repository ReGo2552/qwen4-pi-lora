export async function run(page,{expect}) {
  for(const [title,source] of [["Лист","ёж\nplus+строка"],["A",""]]){
    await page.locator("#title").fill(title);
    await page.locator("#file").setInputFiles({name:"source.txt",mimeType:"text/plain",buffer:Buffer.from(source,"utf8")});
    const waiting=page.waitForRequest(r=>new URL(r.url()).pathname==="/api/proof" && r.method()==="POST");
    await page.locator("#proof button").click();
    const req=await waiting;
    expect.ok((await req.allHeaders())["content-type"].startsWith("multipart/form-data;"),"multipart request");
    const text=title+"\n"+source;
    const expected=title+" ["+Buffer.byteLength(text,"utf8")+"]\n"+text;
    await page.waitForFunction(w=>document.querySelector("#receipt").textContent===w,expected);
    expect.equal(await page.locator("#receipt").textContent(),expected,"exact receipt");
  }
}
