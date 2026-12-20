export async function run(page, {expect}) {
  const checks=[[{"names": "Ada, Bea, Cy", "offset": "-1"}, ["Cy", "Ada", "Bea"]], [{"names": "A,B,A", "offset": "7"}, ["B", "A", "A"]], [{"names": "", "offset": "5"}, []]];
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
