const scenarios = [
  [
    [
      [
        "ring",
        ""
      ],
      [
        "open",
        ""
      ],
      [
        "move",
        "4"
      ],
      [
        "ring",
        ""
      ],
      [
        "close",
        ""
      ]
    ],
    "",
    "1/shut/1"
  ],
  [
    [
      [
        "move",
        "5"
      ],
      [
        "open",
        ""
      ],
      [
        "ring",
        ""
      ]
    ],
    "",
    "5/open/0"
  ],
  [
    [
      [
        "open",
        ""
      ],
      [
        "ring",
        ""
      ],
      [
        "ring",
        ""
      ]
    ],
    "",
    "1/open/2"
  ]
];
export async function run(page, { expect, viewport }) {
  const output = page.locator('#result');
  for (const [source, option, answer] of scenarios) {
    await page.locator('button[type=reset]').click();
    for (const [cmd, value] of source) {
      await page.locator('#entry').fill(value);
      await page.locator('[data-command="'+cmd+'"]').click();
    }
    expect.equal(await page.locator('#trail li').count(), source.length, 'submitted actions stay visible');
    if (source.length) {
      const [action, value] = source.at(-1);
      expect.equal(await page.locator('#trail li').last().textContent(), [action,value].filter(Boolean).join(' · '), 'last visible operation and argument');
    }
    expect.equal((await output.textContent()).trim(), String(answer), "model-lift at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Start over",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "1/shut/0", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
