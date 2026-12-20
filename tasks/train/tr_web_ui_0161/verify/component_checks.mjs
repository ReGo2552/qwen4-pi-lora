const samples = [
  {
    "steps": [
      [
        "enter",
        ""
      ],
      [
        "enter",
        ""
      ],
      [
        "limit",
        "1"
      ]
    ],
    "field": "occupancy",
    "value": "2/1"
  },
  {
    "steps": [
      [
        "room",
        "nook"
      ],
      [
        "enter",
        ""
      ],
      [
        "enter",
        ""
      ],
      [
        "enter",
        ""
      ],
      [
        "limit",
        "1"
      ],
      [
        "exit",
        ""
      ]
    ],
    "field": "lamp",
    "value": "full"
  },
  {
    "steps": [
      [
        "room",
        "nook"
      ],
      [
        "enter",
        ""
      ],
      [
        "room",
        "hall"
      ],
      [
        "exit",
        ""
      ]
    ],
    "field": "occupancy",
    "value": "0/3"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#quiet-sign');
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
  const inputs=root.locator('form [name=value]'); for (let i=0;i<await inputs.count();i++){const field=inputs.nth(i); if(await field.evaluate(e=>e.tagName)==='SELECT'){const values=await field.locator('option').evaluateAll(opts=>opts.map(o=>o.value));await field.selectOption(values[(i+1)%values.length]);}else await field.fill(String(i+4));} const vals=await inputs.evaluateAll(xs=>xs.map(e=>e.value)); await page.reload(); const restored=await inputs.evaluateAll(xs=>xs.map(e=>e.value)); same(JSON.stringify(restored),JSON.stringify(vals),'restore each individual field');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
