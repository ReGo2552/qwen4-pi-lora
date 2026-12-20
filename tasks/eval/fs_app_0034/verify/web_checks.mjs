export async function run(page, {expect}) {
  const checks=[[{"lines": "Tea|Mint\ta\\b"}, ["| Dish | Note |", "| --- | --- |", "| Tea\\|Mint | a\\\\b |"]], [{"lines": "Scone\t\nignore\n\tblank"}, ["| Dish | Note |", "| --- | --- |", "| Scone |  |"]], [{"lines": ""}, ["| Dish | Note |", "| --- | --- |"]]];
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
