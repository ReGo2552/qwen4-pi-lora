export async function run(page,{baseUrl,expect}) {
  const near=page.locator('button[data-pad="near"]'),far=page.locator('button[data-pad="far"]');
  const sent=[];
  page.on("request",r=>{if(r.method()==="POST"&&new URL(r.url()).pathname.includes("/imprint"))sent.push(new URL(r.url()).pathname)});
  const count=async()=>await (await page.request.get(baseUrl+"/api/stamps")).json();
  const down=async button=>{
    await button.scrollIntoViewIfNeeded();
    const box=await button.boundingBox();
    await page.mouse.move(box.x+box.width/2,box.y+box.height/2);
    await page.mouse.down();
  };
  await far.evaluate(node=>node.addEventListener("pointerdown",e=>{window.gestureId=e.pointerId},{once:true}));
  await down(far);
  expect.equal(sent.length,0,"pointerdown has not submitted");
  expect.equal((await count()).far,0,"no state change while pressed");
  await far.evaluate(el=>el.dispatchEvent(new PointerEvent("pointercancel",{pointerId:window.gestureId,bubbles:true})));
  await page.mouse.up();
  expect.equal((await count()).far,0,"cancelled press is not accepted");
  await down(near);await page.mouse.move(2,2);await page.mouse.up();
  expect.equal((await count()).near,0,"release outside does not stamp");
  expect.equal(sent.length,0,"both cancelled gestures sent nothing");
  await far.click();
  await page.waitForFunction(()=>document.querySelector('[data-total="far"]').value==="1");
  await near.press("Enter");
  await page.waitForFunction(()=>document.querySelector('[data-total="near"]').value==="1");
  const actual=await count();expect.equal(actual.far,1,"far count");expect.equal(actual.near,1,"near count");
  expect.equal(JSON.stringify(sent),JSON.stringify(["/api/stamps/far/imprint","/api/stamps/near/imprint"]),"one POST per accepted gesture");
}
