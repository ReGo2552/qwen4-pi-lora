export async function run(page, {expect}) {
  const checks=[[{"from": "8", "through": "10"}, ["8 A:hands", "8 B:echo", "10 A:song"]], [{"from": "1", "through": "3"}, ["1 A:open", "3 B:light"]], [{"from": "9", "through": "8"}, []]];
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
