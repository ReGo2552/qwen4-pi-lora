const scenarios = [
  [
    "-10 170 260",
    "0",
    "10 10 80"
  ],
  [
    "1 181",
    "180",
    "1 1"
  ],
  [
    "x",
    "0",
    "—"
  ]
];
export async function run(page, { expect, viewport }) {
  const output = page.locator('#result');
  for (const [source, option, answer] of scenarios) {
    await page.locator('#source').fill(source);
    await page.locator('#setting').fill(option);
    await page.locator('button[type=submit]').click();
    expect.equal((await output.textContent()).trim(), String(answer), "calligraphy-slant at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Sample",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "10 30", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
