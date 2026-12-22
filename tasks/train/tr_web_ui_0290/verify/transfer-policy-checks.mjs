const cases = [
  {
    "a": "copyMove",
    "b": "move+copy>auto link>copy copy+link>move",
    "want": "move none none"
  },
  {
    "a": "uninitialized",
    "b": "link+copy>auto copy>copy none>auto",
    "want": "link copy none"
  },
  {
    "a": "none",
    "b": "move>move copy>auto",
    "want": "none none"
  }
];
export async function run(page,{expect,viewport}) {
  const part=page.locator('#feature');
  const inputA=page.locator('#one'),inputB=page.locator('#two');
  const result=async()=>await page.locator('#answer').textContent();
  const doIt=async id=>await part.locator('[data-do="'+id+'"]').click();
  const same=(got,want,what)=>expect.equal(got,want,'transfer-policy '+what);
  async function sample(k) {
    await inputA.fill(cases[k].a);
    await inputB.fill(cases[k].b);
    await page.locator('button[type="submit"]').click();
  }
  for(const [k,item] of cases.entries()){
    await sample(k);
    same(await result(),item.want,'specimen '+k);
    same(await page.locator('.receipt dd').allTextContents().then(x=>x[1]),item.b,'input receipt');
  }
  const first=await page.locator('.sheet').boundingBox(),second=await page.locator('.readout').boundingBox();
  expect.ok(first && second,'visible workbench');
  if(viewport.width<600) expect.ok(second.y>=first.y+first.height-2,'stacked small screen');
  else expect.ok(second.x>=first.x+first.width-2,'large screen columns');
  await sample(0);
  const choice=part.locator('[data-choice]'),zones=part.locator('[data-zone]'),feedback=part.locator('[data-drop]'),source=part.locator('[data-source]');
same(await source.getAttribute('draggable'),'true','native draggable source');
const announced=await source.evaluate(el=>{let allowed='';const transfer={set effectAllowed(v){allowed=v;},setData(){}};const ev=new Event('dragstart',{bubbles:true});Object.defineProperty(ev,'dataTransfer',{value:transfer});el.dispatchEvent(ev);return allowed;});
same(announced,'copyMove','actual dragstart supplies source effectAllowed');
const firstBtn=zones.nth(0).getByRole('button');await firstBtn.focus();await firstBtn.press('Enter');same(await feedback.textContent(),'move','keyboard preference');
await choice.selectOption('copy');await zones.nth(0).dispatchEvent('drop');same(await feedback.textContent(),'copy','override applies on drop');
const negotiated=await zones.nth(1).evaluate(el=>{let val='';const ev=new Event('dragover',{bubbles:true,cancelable:true});Object.defineProperty(ev,'dataTransfer',{value:{set dropEffect(s){val=s;}}});el.dispatchEvent(ev);return [val,ev.defaultPrevented];});
same(JSON.stringify(negotiated),JSON.stringify(['none',true]),'dragover negotiates against both participants');same(await feedback.textContent(),'none','rejected preview');
same(await inputB.inputValue(),cases[0].b,'no preview mutates log');
}
