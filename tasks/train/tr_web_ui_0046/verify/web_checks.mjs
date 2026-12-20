const scenarios = [
  [
    [
      0,
      4,
      2
    ],
    "down",
    "A3 A4 C4"
  ],
  [
    [
      9,
      13,
      15
    ],
    "up",
    "B1 D1 B2"
  ],
  [
    [
      8
    ],
    "side",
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
    expect.equal((await output.textContent()).trim(), String(answer), "bead-gravity at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Clear board",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "empty", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
