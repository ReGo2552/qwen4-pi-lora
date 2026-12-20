export async function run(page,{expect}) {
  const box=page.locator("#draft");
  await page.waitForFunction(()=>document.querySelector("#draft").value.endsWith("остаётся в работе.\n")&&document.querySelector("#margin-data").textContent.startsWith("0:"));
  expect.ok((await box.inputValue()).startsWith("  Полевой лист\n"),"leading whitespace from real text response");
  const text="  Личный черновик\n"+(await box.inputValue());
  await box.fill(text);
  await page.evaluate(()=>{
    const draft=document.querySelector("#draft");
    window.originalDraft=draft;
    draft.setSelectionRange(3,10,"backward");
    draft.scrollTop=94;
  });
  async function snapshot(){
    return await box.evaluate(el=>({same:window.originalDraft===el,value:el.value,start:el.selectionStart,end:el.selectionEnd,direction:el.selectionDirection,top:el.scrollTop}));
  }
  const before=await snapshot();
  expect.ok(before.top>0,"real vertically scrolled draft");
  for(const n of [1,2]){
    const response=page.waitForResponse(r=>new URL(r.url()).pathname==="/api/margin/advance"&&r.request().method()==="POST");
    await page.locator("#advance").click();
    const patch=await (await response).json();
    expect.equal(Object.keys(patch).sort().join(","),"note,revision","only margin fields");
    expect.equal(patch.revision,n,"progress revision");expect.equal(patch.note,"проверка "+n,"progress note");
    await page.waitForFunction(v=>document.querySelector("#margin-data").textContent===v,n+": проверка "+n);
    expect.equal(JSON.stringify(await snapshot()),JSON.stringify(before),"draft node, selection, scroll and text survived patch "+n);
  }
  await page.reload();
  await page.waitForFunction(()=>document.querySelector("#margin-data").textContent==="2: проверка 2"&&document.querySelector("#draft").value.startsWith("  Полевой лист"));
}
