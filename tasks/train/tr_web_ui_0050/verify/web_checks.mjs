const scenarios = [
  [
    [
      0,
      2,
      4,
      6,
      8,
      10,
      12,
      14
    ],
    "2,1",
    "periodic"
  ],
  [
    [
      1
    ],
    "2,2",
    "D1"
  ],
  [
    [
      0
    ],
    "3,2",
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
    expect.equal((await output.textContent()).trim(), String(answer), "stamp-sieves at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Clear board",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "periodic", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
