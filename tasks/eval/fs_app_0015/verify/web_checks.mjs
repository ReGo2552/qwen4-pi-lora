export async function run(page, {expect}) {
  const checks=[[{"lines": "100:1\n80:3\n:8"}, ["count=2", "mean=85.0"]], [{"lines": "40:2\n80:0\nno"}, ["count=1", "mean=40.0"]], [{"lines": "101:2\n3:-1"}, []]];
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
