export async function run(page,{expect,viewport}){
 const field=page.getByLabel('Galley copy'),button=page.getByRole('button',{name:'Enclose selection'});
 const selection=()=>field.evaluate(el=>[el.selectionStart,el.selectionEnd,el===document.activeElement].join('/'));
 await field.fill('oak 🌿 oak');
 await field.evaluate(el=>{el.focus();el.setSelectionRange(7,10);});
 await button.click();
 expect.equal(await field.inputValue(),'oak 🌿 [oak]','selected occurrence, not first textual match');
 expect.equal(await selection(),'8/11/true','keep focus and interior range at '+viewport.label);
 await button.click();
 expect.equal(await field.inputValue(),'oak 🌿 [[oak]]','second action encloses exactly the retained selection');
 await field.fill('🌼ab');
 await field.evaluate(el=>{el.focus();el.setSelectionRange(2,2);});
 await button.click();
 expect.equal(await field.inputValue(),'🌼[]ab','collapsed range inserts a pair at cursor');
 expect.equal(await selection(),'3/3/true','caret between brackets');
 await page.keyboard.type('x');expect.equal(await field.inputValue(),'🌼[x]ab','normal typing resumes inside the pair');
 await page.getByRole('button',{name:'Restore copy'}).click();
 expect.equal(await field.inputValue(),'oak oak','original copy restored');
 expect.equal(await selection(),'0/0/true','reset restores initial range');
}
