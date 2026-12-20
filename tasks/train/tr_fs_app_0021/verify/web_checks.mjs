export async function run(page,{expect}) {
  const at=id=>page.locator('#deck li[data-id="'+id+'"] button[data-remove]');
  const ids=async()=>await page.locator("#deck li").evaluateAll(items=>items.map(x=>x.dataset.id).join(","));
  async function removes(id,key,focusId,want){
    const waiting=page.waitForRequest(r=>r.method()==="DELETE"&&new URL(r.url()).pathname==="/api/deck/"+id);
    await at(id).focus();await at(id).press(key);await waiting;
    await at(id).waitFor({state:"detached"});
    expect.equal(await ids(),want,"remaining order");
    const selector=focusId==="add"?"#add":'#deck li[data-id="'+focusId+'"] button';
    expect.ok(await page.locator(selector).evaluate(node=>node===document.activeElement),"focus on "+focusId);
  }
  await removes("p2","Delete","p8","p7,p8,p4");
  await removes("p4","Enter","add","p7,p8");
  await page.keyboard.press("Enter");
  await at("n1").waitFor({state:"visible"});
  expect.equal(await ids(),"p7,p8,n1","append keeps previous order");
  await removes("n1","Delete","add","p7,p8");
  await page.reload();await at("p8").waitFor({state:"visible"});
  expect.equal(await ids(),"p7,p8","server remembers deletions");
}
