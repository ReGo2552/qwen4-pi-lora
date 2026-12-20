const samples = [
  {
    "steps": [
      [
        "hoist",
        "A"
      ],
      [
        "acknowledge",
        ""
      ],
      [
        "hoist",
        "A"
      ],
      [
        "acknowledge",
        ""
      ]
    ],
    "field": "book",
    "value": "A"
  },
  {
    "steps": [
      [
        "hoist",
        "B"
      ],
      [
        "acknowledge",
        ""
      ],
      [
        "lower",
        ""
      ],
      [
        "hoist",
        "B"
      ],
      [
        "acknowledge",
        ""
      ]
    ],
    "field": "book",
    "value": "BB"
  },
  {
    "steps": [
      [
        "hoist",
        "D"
      ],
      [
        "acknowledge",
        ""
      ],
      [
        "hoist",
        "C"
      ]
    ],
    "field": "status",
    "value": "waiting"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#boat-flags');
  const start = root.locator('[data-start]');
  async function drive([intent, value]) {
    const form = root.locator('form[data-intent="' + intent + '"]');
    const entry = form.locator('[name=value]');
    if (await entry.count()) {
      const tag = await entry.evaluate(el => el.tagName);
      if (tag === 'SELECT') await entry.selectOption(value);
      else await entry.fill(value);
    }
    await form.getByRole('button').click({force:true});
  }
  const inspect = () => root.locator('[data-field]').evaluateAll(nodes =>
    JSON.stringify(nodes.map(n => [n.dataset.field, n.textContent])));
  const kind = side => root.locator('[data-version="' + side + '"]').click({force:true});
  const same = (actual,want,label) => expect.equal(actual,want,label+' at '+viewport.label);
  for (const c of samples) {
    await start.click({force:true});
    for (const action of c.steps) await drive(action);
    const field = root.locator('[data-field="'+c.field+'"]');
    same((await field.textContent()).trim(),c.value,c.field);
  }
  const pinButtons=root.locator('[data-pin]');const initial=await inspect();const label=await pinButtons.last().getAttribute('data-pin');await pinButtons.last().click({force:true});same(await pinButtons.first().getAttribute('data-pin'),label,'pin first');await pinButtons.first().click({force:true});same(await inspect(),initial,'unpin restores order');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
