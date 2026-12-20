export async function run(page,{expect}) {
  const b=page.locator("#board");await b.scrollIntoViewIfNeeded();
  for(const [dx,dy] of [[.271,.721],[.827,.319]]){
    const box=await b.boundingBox();const px=Math.floor(box.x+dx*box.width),py=Math.floor(box.y+dy*box.height);
    const x=Math.floor(32+(px-box.x)*80/box.width),y=Math.floor(16+(py-box.y)*40/box.height),want=x+","+y;
    const event=page.waitForRequest(r=>r.method()==="POST"&&new URL(r.url()).pathname==="/api/point");
    await page.mouse.click(px,py);const got=(await event).postDataJSON();
    expect.equal(got.x,x,"SVG X");expect.equal(got.y,y,"SVG Y");
    await page.waitForFunction(s=>document.querySelector("#picked").value===s,want);
    const marker=page.locator("#marker");
    expect.equal(Number(await marker.getAttribute("cx")),x+.5,"cell center X");expect.equal(Number(await marker.getAttribute("cy")),y+.5,"cell center Y");
    await page.reload();await page.waitForFunction(s=>document.querySelector("#picked").value===s,want);
  }
}
