export async function run(page, {expect}) {
  const checks=[[{"action": "start", "tick": "10"}, ["running", "elapsed=0"]], [{"action": "read", "tick": "14"}, ["running", "elapsed=4"]], [{"action": "pause", "tick": "16"}, ["paused", "elapsed=6"]], [{"action": "start", "tick": "20"}, ["running", "elapsed=6"]], [{"action": "pause", "tick": "22"}, ["paused", "elapsed=8"]], [{"action": "read", "tick": "3"}, ["paused", "elapsed=8"]]];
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
