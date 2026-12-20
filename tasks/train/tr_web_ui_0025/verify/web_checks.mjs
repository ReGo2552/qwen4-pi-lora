const scenarios = [
  [
    "10",
    "5,0",
    "V5"
  ],
  [
    "5",
    "3,5",
    "plain"
  ],
  [
    "0",
    "1,0",
    "invalid"
  ]
];
export async function run(page, { expect, viewport }) {
  const output = page.locator('#result');
  for (const [source, option, answer] of scenarios) {
    await page.locator('#source').fill(source);
    await page.locator('#setting').fill(option);
    await page.locator('button[type=submit]').click();
    expect.equal((await output.textContent()).trim(), String(answer), "draft-pleats at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Sample",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "V1 M4 V7", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
