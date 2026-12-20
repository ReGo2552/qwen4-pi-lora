const scenarios = [
  [
    [
      [
        "type",
        "Ink"
      ],
      [
        "flip",
        ""
      ],
      [
        "type",
        "Side"
      ],
      [
        "save",
        ""
      ]
    ],
    "",
    "back:Side [clean] / front=- / back=Side"
  ],
  [
    [
      [
        "type",
        "one"
      ],
      [
        "save",
        ""
      ],
      [
        "type",
        "draft"
      ],
      [
        "flip",
        ""
      ],
      [
        "type",
        "two"
      ],
      [
        "revert",
        ""
      ],
      [
        "flip",
        ""
      ]
    ],
    "",
    "front:draft [dirty] / front=one / back=-"
  ],
  [
    [
      [
        "type",
        "quick"
      ],
      [
        "revert",
        ""
      ]
    ],
    "",
    "front:- [clean] / front=- / back=-"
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
    expect.equal((await output.textContent()).trim(), String(answer), "flipcard-proof at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Start over",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "front:- [clean] / front=- / back=-", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
