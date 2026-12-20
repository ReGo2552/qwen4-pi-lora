export async function run(page,{expect}){
 const draft=page.getByLabel('Caption draft'),rows=page.locator('#published li');
 await draft.focus();await draft.dispatchEvent('compositionstart',{data:''});
 expect.equal(await page.locator('#indicator').textContent(),'Composing','composition is visible');
 await draft.fill('cafe');await draft.dispatchEvent('keydown',{key:'Enter',isComposing:true,bubbles:true,cancelable:true});
 expect.equal(await rows.count(),0,'candidate confirmation is not publication');
 await draft.fill('café');await draft.dispatchEvent('keydown',{key:'Enter',isComposing:false,bubbles:true,cancelable:true});
 expect.equal(await rows.count(),0,'tracked composition guards even a false native flag');
 await draft.dispatchEvent('compositionend',{data:'é'});expect.equal(await rows.count(),0,'composition completion alone publishes nothing');
 await draft.press('Enter');expect.equal(await rows.allTextContents().then(x=>x.join('|')),'café','next unmodified Enter publishes once');
 expect.equal(await draft.inputValue(),'','successful publish clears draft');
 await draft.fill('line one');await draft.press('Shift+Enter');await page.keyboard.insertText('line two');
 expect.equal(await rows.count(),1,'Shift+Enter does not publish');
 await draft.press('Enter');expect.equal(await rows.last().textContent(),'line one\nline two','embedded newline is preserved');
 await draft.fill('   ');await draft.press('Enter');expect.equal(await rows.count(),2,'blank text is not published');
}
