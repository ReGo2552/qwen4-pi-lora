export async function run(page, {expect}) {
  const checks=[[{"lines": "1 2 3\n4 5 6", "orientation": "cw"}, ["P2", "2 3", "15", "4 1", "5 2", "6 3"]], [{"lines": "3 0\n2 15", "orientation": "normal"}, ["P2", "2 2", "15", "3 0", "2 15"]], [{"lines": "1 2\n4", "orientation": "normal"}, []]];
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
