export async function run(page, {expect}) {
  const checks=[[{"lines": "59:59\n0:02\ninvalid"}, ["tracks=2", "1:00:01"]], [{"lines": "1:5\n1:60\n1:+9\n0:00"}, ["tracks=1", "0:00:00"]], [{"lines": "125:13"}, ["tracks=1", "2:05:13"]]];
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
