const scenarios = [
  [
    "-1",
    "15",
    "-0.25 mm"
  ],
  [
    "0",
    "19",
    "0.95 mm"
  ],
  [
    "5",
    "20",
    "invalid"
  ]
];
export async function run(page, { expect, viewport }) {
  const output = page.locator('#result');
  for (const [source, option, answer] of scenarios) {
    await page.locator('#dial-a').fill(String(source));
    await page.locator('#dial-b').fill(String(option));
    await page.locator('#dial-b').press('Tab');
    expect.equal((await output.textContent()).trim(), String(answer), "vernier-notebook at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Home",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "3.10 mm", 'reset restores the initial reading');
  const a=page.locator('#dial-a'), b=page.locator('#dial-b');
  const first=Number(await a.inputValue()), calibration=await b.inputValue(), initial=await output.textContent();
  await page.getByRole('button',{name:'Increase first dial'}).click();
  expect.equal(Number(await a.inputValue()), first+1, 'positive nudge changes the primary dial');
  expect.equal(await b.inputValue(), calibration, 'secondary calibration was not nudged');
  await page.getByRole('button',{name:'Decrease first dial'}).click();
  expect.equal(Number(await a.inputValue()), first, 'negative nudge returns to the first value');
  expect.equal(await output.textContent(), initial, 'reading restored after a round trip');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
