export async function run(page,{expect,viewport}){
 const sel=page.getByLabel('Illustration'),img=page.locator('#proof');
 async function inspect(name){
   await page.waitForFunction(()=>{const el=document.querySelector('#proof');return el.complete&&el.naturalWidth>0;});
   const info=await img.evaluate(async el=>{await el.decode();return [el.naturalWidth,el.naturalHeight,el.alt,decodeURIComponent(el.currentSrc)];});
   const size=viewport.width<600?[120,180]:[240,120];
   expect.equal(info[0],size[0],'selected resource intrinsic width');
   expect.equal(info[1],size[1],'selected resource intrinsic height');
   expect.equal(info[2],name,'selected artwork alternative');
   expect.ok(info[3].includes('<title>'+name+'</title>'),'decoded source points to the chosen local illustration');
   expect.equal(await page.locator('#caption').textContent(),name,'figure caption tracks selected resource');
 }
 await inspect('Reed');await sel.selectOption('arch');await inspect('Arch');
 await page.getByRole('button',{name:'Return to Reed'}).click();await inspect('Reed');
}
