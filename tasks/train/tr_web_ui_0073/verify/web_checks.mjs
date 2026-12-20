const scenarios = [
  [
    [
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "blue",
        ""
      ]
    ],
    "",
    "10:11 / playing"
  ],
  [
    [
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ]
    ],
    "",
    "11:0 / red"
  ],
  [
    [
      [
        "red",
        ""
      ],
      [
        "blue",
        ""
      ],
      [
        "new",
        ""
      ]
    ],
    "",
    "0:0 / playing"
  ]
];
export async function run(page, { expect, viewport }) {
  expect.equal(await page.locator('#commands button').count(), 3, 'all named operations are available');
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
    expect.equal((await output.textContent()).trim(), String(answer), "tie-break at " + viewport.label + ': ' + JSON.stringify(source));
  }
  await page.getByRole('button', {name:"Start over",exact:true}).click();
  expect.equal((await output.textContent()).trim(), "0:0 / playing", 'reset restores the initial reading');
  const metrics = await page.locator('main').evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(metrics[0] <= metrics[1] + 1, 'content fits after interactions');
}
