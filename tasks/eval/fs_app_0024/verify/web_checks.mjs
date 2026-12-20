export async function run(page, {expect}) {
  const checks=[[{"action": "join", "name": "A"}, ["seat:A"]], [{"action": "join", "name": "B"}, ["seat:A", "seat:B"]], [{"action": "join", "name": "C"}, ["seat:A", "seat:B", "wait:C"]], [{"action": "join", "name": "D"}, ["seat:A", "seat:B", "wait:C", "wait:D"]], [{"action": "leave", "name": "A"}, ["seat:B", "seat:C", "wait:D"]], [{"action": "join", "name": "C"}, ["seat:B", "seat:C", "wait:D"]], [{"action": "leave", "name": "D"}, ["seat:B", "seat:C"]]];
  for (const [fields,expected] of checks) {
    for (const [key,value] of Object.entries(fields)) await page.locator('#'+key).fill(String(value));
    await page.locator('#run').click();
    await page.waitForFunction(rows => {
       const actual=[...document.querySelectorAll('#results li')].map(e=>e.textContent);
       return document.querySelector('#status').textContent===String(rows.length) && JSON.stringify(actual)===JSON.stringify(rows);
    },expected,{timeout:3500});
    expect.equal(JSON.stringify(await page.locator('#results li').allTextContents()),JSON.stringify(expected),'rendered result for '+JSON.stringify(fields));
  }

  const expected=checks[checks.length-1][1];
  await page.setViewportSize({width:390,height:844});
  await page.reload({waitUntil:'networkidle'});
  await page.waitForFunction(rows => {
     const items=[...document.querySelectorAll('#results li')].map(e=>e.textContent);
     return document.querySelector('#status').textContent===String(rows.length) && JSON.stringify(items)===JSON.stringify(rows);
  },expected,{timeout:3500});
  expect.equal(await page.locator('#results li').count(),expected.length,'server snapshot survives reload at mobile width');
}
