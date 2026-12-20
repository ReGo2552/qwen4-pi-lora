const samples = [
  {
    "steps": [
      [
        "stop",
        "2"
      ],
      [
        "stop",
        "3"
      ],
      [
        "run",
        "left"
      ],
      [
        "run",
        "left"
      ]
    ],
    "field": "pos",
    "value": "2"
  },
  {
    "steps": [
      [
        "stop",
        "8"
      ],
      [
        "stop",
        "6"
      ],
      [
        "run",
        "right"
      ],
      [
        "lift",
        "8"
      ],
      [
        "run",
        "right"
      ]
    ],
    "field": "pos",
    "value": "10"
  },
  {
    "steps": [
      [
        "stop",
        "5"
      ],
      [
        "stop",
        "0"
      ],
      [
        "stop",
        "2"
      ],
      [
        "stop",
        "2"
      ]
    ],
    "field": "stops",
    "value": "2"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#bead-stops');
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
  for (const c of samples.slice(0,1)) {
    if (c.steps.length < 1) continue;
    await start.click({force:true});
    const origin = await inspect();
    const chain = [...c.steps];
    const tail = chain.pop();
    for (const action of chain) await drive(action);
    const snapshot = await inspect(); await kind('one'); await drive(tail); await kind('two'); same(await inspect(),snapshot,'snapshot recall');
  }
  await start.click({force:true});
  const sheet=root.locator('[data-sheet]');
  const clickRow=(k)=>sheet.locator('[data-row="'+k+'"]').click({force:true});
  const selected="3", listed=["1", "3", "5", "7", "9"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"free",'subject reading before operation');
const q=sheet.locator('[data-find]'), toggle=sheet.locator('[data-only]');
  await q.fill('no-such-row');await toggle.check();same(await sheet.locator('tr[data-entry]:visible').count(),0,'both row filters, not either');
  await q.fill(selected.toUpperCase());same(await sheet.locator('tr[data-entry]:visible').count(),1,'matching available row');await clickRow(selected);
  same((await root.locator('.reading [data-field="'+"stops"+'"]').textContent()).trim(),"3",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
