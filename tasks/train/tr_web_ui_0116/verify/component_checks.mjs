const samples = [
  {
    "steps": [
      [
        "slot",
        "7"
      ],
      [
        "turn",
        "next"
      ]
    ],
    "field": "slot",
    "value": "7"
  },
  {
    "steps": [
      [
        "slot",
        "2"
      ],
      [
        "pencil",
        "blue"
      ],
      [
        "turn",
        "next"
      ],
      [
        "pencil",
        "rust"
      ],
      [
        "turn",
        "prev"
      ]
    ],
    "field": "spread",
    "value": "—/blue"
  },
  {
    "steps": [
      [
        "slot",
        "1"
      ],
      [
        "pencil",
        "x"
      ],
      [
        "slot",
        "2"
      ],
      [
        "pencil",
        "y"
      ],
      [
        "blot",
        ""
      ]
    ],
    "field": "count",
    "value": "0"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#ring-binder');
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
    const atHead=await inspect(); await drive(tail); const atEnd=await inspect(); if(atHead !== atEnd) {await kind('one'); same(await inspect(),atHead,'undo'); await kind('two'); same(await inspect(),atEnd,'replay');}
  }
  await start.click({force:true});
  const sheet=root.locator('[data-sheet]');
  const clickRow=(k)=>sheet.locator('[data-row="'+k+'"]').click({force:true});
  const selected="3", listed=["1", "2", "3", "4", "5", "6", "7", "8"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"empty",'subject reading before operation');
await clickRow(selected);same(await inspect(),originSheet,'dry review only');
  const proposal=sheet.locator('[data-diff="'+"slot"+'"] [data-after]');
  same((await proposal.textContent()).trim(),"3",'predicted resulting field');
  await sheet.locator('[data-use]').click({force:true});
  same((await root.locator('.reading [data-field="'+"slot"+'"]').textContent()).trim(),"3",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
