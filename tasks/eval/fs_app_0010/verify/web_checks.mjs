export async function run(page, {expect}) {
  const checks=[[{"values": "0,39,40,69,70,100"}, ["low=2", "mid=2", "high=2"]], [{"values": "70,70,-1,101,noise"}, ["low=0", "mid=0", "high=2"]], [{"values": ""}, ["low=0", "mid=0", "high=0"]]];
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
