export async function run(page,{expect,viewport}){
 const field=page.getByLabel('Alternative text'),role=page.getByLabel('Purpose');
 const img=page.locator('#figure'),status=page.locator('#audit');
 expect.equal(await img.getAttribute('alt'),'Folded paper','initial informative image');
 await field.fill('  Sage  fold  ');
 expect.equal(await img.getAttribute('alt'),'Sage  fold','trim edges only');
 await role.selectOption('decorative');
 expect.equal(await img.getAttribute('alt'),'','decorative has a present empty attribute');
 expect.equal(await field.isDisabled(),true,'decorative editing disabled');
 expect.equal(await status.textContent(),'Decorative','role is announced');
 await role.selectOption('informative');
 expect.equal(await field.inputValue(),'  Sage  fold  ','draft survives role switches');
 expect.equal(await img.getAttribute('alt'),'Sage  fold','saved draft affects image again');
 await field.fill('   ');
 expect.equal(await img.getAttribute('alt'),null,'incomplete informative image removes attribute');
 expect.equal(await status.textContent(),'Missing','missing name is signalled');
 await role.selectOption('decorative');
 expect.equal(await img.getAttribute('alt'),'','absence and intentional empty are not interchangeable');
 await page.getByRole('button',{name:'Restore sample'}).click();
 expect.equal(await field.isEnabled(),true,'sample restored with editing enabled');
 expect.equal(await img.getAttribute('alt'),'Folded paper','restore sample attribute');
 expect.ok(await img.evaluate(n=>n.complete && n.naturalWidth>0),'local sample image decoded at '+viewport.label);
}
