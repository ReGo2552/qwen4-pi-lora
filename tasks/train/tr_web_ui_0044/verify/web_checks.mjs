const scenarios = [
  [
    [
      1,
      2,
      5,
      6,
      9,
      10,
      13,
      14
    ],
    "2",
    "0"
  ],
  [
    [
      0,
      4,
      8,
      12
    ],
    "3",
    "12"
  ],
  [
    [],
    "7",
    "invalid"
  ]
];
export async function run(page, { expect, viewport }) {
  const output = page.locator('#result');
  for (const [source, option, answer] of scenarios) {
    await page.locator('button[type=reset]').click();
    await page.locator('#setting').fill(option);
    for (const index of source) await page.locator('[data-cell="'+index+'"]').click();
    await page.locator('button[type=submit]').click();
    expect.equal(await page.locator('[data-cell][aria-pressed=true]').count(), source.length, 'active tile count');
    expect.equal((await output.textContent()).trim(), String(answer), "cutout-platen at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Clear board",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "16", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
