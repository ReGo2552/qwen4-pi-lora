export async function run(page, {expect}) {
  const checks=[[{"portions": "1"}, ["flour: 63 g", "yeast: 2 g", "eggs: 1 pcs"]], [{"portions": "8"}, ["flour: 500 g", "yeast: 14 g", "eggs: 4 pcs"]], [{"portions": "0"}, []]];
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
