export async function run(page,{expect}){
 const draft=page.getByLabel('Pencil draft'),loc=page.getByLabel('Notation'),stored=page.locator('#stored');
 const ok=page.getByRole('button',{name:'Engrave figure'}),revert=page.getByRole('button',{name:'Revert draft'});
 expect.equal(await stored.textContent(),'1.25','known engraved starting value');
 await draft.fill('-0,50');
 expect.equal(await draft.getAttribute('aria-invalid'),'true','comma draft invalid in dot notation');
 await ok.click();
 expect.equal(await stored.textContent(),'1.25','invalid submit cannot overwrite');
 await loc.selectOption('ru');
 expect.equal(await draft.inputValue(),'-0,50','change notation preserves raw pencil text');
 expect.equal(await draft.getAttribute('aria-invalid'),'false','draft revalidated under new notation');
 expect.equal(await stored.textContent(),'1,25','only the engraving display was reformatted');
 await draft.press('Enter');
 expect.equal(await stored.textContent(),'-0,50','negative fraction with zero whole part commits');
 await draft.fill('-');
 await loc.selectOption('en');
 expect.equal(await draft.inputValue(),'-','partial editing survives notation change');
 await revert.click();
 expect.equal(await draft.inputValue(),'-0.50','revert rehydrates committed number in current notation');
 for (const bad of ['99.125','1,000.00','10000','1e2']) {
   await draft.fill(bad);await ok.click();expect.equal(await stored.textContent(),'-0.50','rejected '+bad);
 }
 await draft.fill('+004.1');await ok.click();
 expect.equal(await stored.textContent(),'4.10','commit canonicalizes only display');
 expect.equal(await draft.inputValue(),'+004.1','valid raw remains editable');
}
