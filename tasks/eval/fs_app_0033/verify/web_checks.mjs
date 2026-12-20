export async function run(page, {expect}) {
  const checks=[[{"lines": "zen|2\nink|3\nzen|-2"}, ["{\"lane\":\"zen\",\"sum\":0}", "{\"lane\":\"ink\",\"sum\":3}"]], [{"lines": "a\"b|3\nbad|x\nя|-1"}, ["{\"lane\":\"a\\\"b\",\"sum\":3}", "{\"lane\":\"я\",\"sum\":-1}"]], [{"lines": "none|x"}, []]];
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
