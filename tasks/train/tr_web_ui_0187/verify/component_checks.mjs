const samples = [
  {
    "steps": [
      [
        "tap",
        "L"
      ],
      [
        "tap",
        "L"
      ],
      [
        "tap",
        "R"
      ],
      [
        "tap",
        "R"
      ],
      [
        "tap",
        "L"
      ]
    ],
    "field": "duos",
    "value": "LR/RL"
  },
  {
    "steps": [
      [
        "tap",
        "R"
      ],
      [
        "rest",
        ""
      ],
      [
        "tap",
        "L"
      ]
    ],
    "field": "waiting",
    "value": "L"
  },
  {
    "steps": [
      [
        "tap",
        "R"
      ],
      [
        "tap",
        "L"
      ],
      [
        "tap",
        "L"
      ],
      [
        "erase",
        ""
      ]
    ],
    "field": "waiting",
    "value": "L"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#floor-taps');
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
  const b=root.locator('form button[type=submit]'); const origin=await inspect(); await b.first().focus();await page.keyboard.press('Shift+F6');same(await b.last().evaluate(e=>e===document.activeElement),true,'wrap back');await page.keyboard.press('F6');same(await b.first().evaluate(e=>e===document.activeElement),true,'wrap forward');same(await inspect(),origin,'no actions on F6');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
