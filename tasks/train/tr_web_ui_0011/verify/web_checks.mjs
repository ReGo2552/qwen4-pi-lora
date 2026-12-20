const scenarios = [
  [
    "Fox: now: here\nFOX: again\nB: no",
    " Fox ",
    "now: here / again"
  ],
  [
    "A:   \nunknown",
    "A",
    "offstage"
  ]
];
export async function run(page, { expect, viewport }) {
  const output = page.locator('#result');
  for (const [source, option, answer] of scenarios) {
    await page.locator('#source').fill(source);
    await page.locator('#setting').fill(option);
    await page.locator('button[type=submit]').click();
    expect.equal((await output.textContent()).trim(), String(answer), "readers-theatre at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Sample",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "Go", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
