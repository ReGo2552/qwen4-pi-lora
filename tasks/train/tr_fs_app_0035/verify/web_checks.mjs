export async function run(page,{expect}) {
  await page.locator('#slip input').fill(" A+B ");
  for (const [k,n] of [["proof",0],["issue",1],["proof",0],["issue",2]]){
    const req=page.waitForRequest(r=>r.method()==="POST"&&new URL(r.url()).pathname==="/api/slip");
    await page.locator('button[value="'+k+'"]').click();const form=new URLSearchParams((await req).postData());
    expect.equal(form.get("intent"),k,"clicked submit button");expect.equal(form.get("label")," A+B ","label round trip");
    const want=k+":"+n+": A+B ";await page.waitForFunction(w=>document.querySelector("#record").value===w,want);
  }
}
