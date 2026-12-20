export async function run(page, {expect}) {
  const checks=[[{"lines": "2028-02-29|Tea, ink; class"}, ["BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Studio//Calendar//EN", "BEGIN:VEVENT", "DTSTART;VALUE=DATE:20280229", "DTEND;VALUE=DATE:20280301", "SUMMARY:Tea\\, ink\\; class", "END:VEVENT", "END:VCALENDAR"]], [{"lines": "2027-12-31|A\\B\nnotaday|skip"}, ["BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Studio//Calendar//EN", "BEGIN:VEVENT", "DTSTART;VALUE=DATE:20271231", "DTEND;VALUE=DATE:20280101", "SUMMARY:A\\\\B", "END:VEVENT", "END:VCALENDAR"]], [{"lines": "oops"}, ["BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Studio//Calendar//EN", "END:VCALENDAR"]]];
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
