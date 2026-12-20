export async function run(page, {expect}) {
  const checks=[[{"left": "1-4,6-10", "right": "4-7,8-12"}, ["6-7", "8-10"]], [{"left": "2-5", "right": "5-8"}, []], [{"left": "0-12", "right": "1-2,3-4,5-6"}, ["1-2", "3-4", "5-6"]]];
  for (const [fields,expected] of checks) {
    for (const [key,value] of Object.entries(fields)) await page.locator('#'+key).fill(String(value));
    await page.locator('#run').click();
    await page.waitForFunction(rows => {
       const actual=[...document.querySelectorAll('#results li')].map(e=>e.textContent);
       return document.querySelector('#status').textContent===String(rows.length) && JSON.stringify(actual)===JSON.stringify(rows);
    },expected,{timeout:3500});
    expect.equal(JSON.stringify(await page.locator('#results li').allTextContents()),JSON.stringify(expected),'rendered result for '+JSON.stringify(fields));
  }
}
