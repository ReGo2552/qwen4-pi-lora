const samples = [
  {
    "steps": [
      [
        "left",
        "oak"
      ],
      [
        "right",
        "bay"
      ],
      [
        "pair",
        ""
      ],
      [
        "left",
        "bay"
      ],
      [
        "right",
        "oak"
      ],
      [
        "pair",
        ""
      ]
    ],
    "field": "pairs",
    "value": "bay/oak:2"
  },
  {
    "steps": [
      [
        "left",
        "fin"
      ],
      [
        "right",
        "fin"
      ],
      [
        "pair",
        ""
      ]
    ],
    "field": "reading",
    "value": "fin/fin"
  },
  {
    "steps": [
      [
        "left",
        "art"
      ],
      [
        "right",
        "ash"
      ],
      [
        "pair",
        ""
      ]
    ],
    "field": "reading",
    "value": "-/-"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#sight-cells');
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
  await start.click({force:true}); const fields=root.locator('.reading dd'); const visible=await fields.evaluateAll(xs=>xs.map(e=>[e.dataset.field,e.textContent])); await root.locator('#compact').check();same(await inspect(),JSON.stringify(visible.filter(([,v])=>v!=='-')),'compact retains meaningful zeroes'); await root.locator('#compact').uncheck();same(await inspect(),JSON.stringify(visible),'expanded');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
