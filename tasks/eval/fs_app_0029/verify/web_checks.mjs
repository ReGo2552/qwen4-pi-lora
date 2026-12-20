export async function run(page, {expect}) {
  const checks=[[{"after": "5", "route": "*"}, ["8:Quay", "13:Grove", "21:Bay"]], [{"after": "", "route": "blue"}, ["2:North", "8:Quay", "13:Grove"]], [{"after": "12", "route": "gold"}, ["21:Bay"]]];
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
