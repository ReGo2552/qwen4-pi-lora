const scenarios = [
  [
    [
      0,
      3,
      7,
      8,
      12,
      15
    ],
    "4",
    "on:G / off:E / tie:CB"
  ],
  [
    [
      0,
      4,
      5,
      9
    ],
    "1",
    "on:G / off:C / tie:E"
  ],
  [
    [
      2
    ],
    "0",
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
    expect.equal((await output.textContent()).trim(), String(answer), "step-audition at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Clear board",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "on:- / off:- / tie:-", 'reset restores the initial reading');
  await page.locator('#setting').fill('4');
  await page.locator('#setting').press('ArrowRight');
  expect.equal(await page.locator('#setting').inputValue(), '1', 'beat keyboard transport wraps');
  await page.locator('#setting').press('ArrowLeft');
  expect.equal(await page.locator('#setting').inputValue(), '4', 'transport rewinds one beat');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
