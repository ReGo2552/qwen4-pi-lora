const samples = [
  {
    "steps": [
      [
        "lay",
        "reed"
      ],
      [
        "lay",
        "fan"
      ],
      [
        "peel",
        ""
      ]
    ],
    "field": "visible",
    "value": "reed"
  },
  {
    "steps": [
      [
        "lay",
        "oak"
      ],
      [
        "face",
        "back"
      ],
      [
        "lay",
        "oak"
      ],
      [
        "lay",
        "star"
      ],
      [
        "face",
        "front"
      ],
      [
        "lay",
        "fern"
      ]
    ],
    "field": "visible",
    "value": "fern/oak/star"
  },
  {
    "steps": [
      [
        "face",
        "back"
      ],
      [
        "lay",
        "pine"
      ],
      [
        "lay",
        "pine"
      ],
      [
        "face",
        "front"
      ],
      [
        "peel",
        ""
      ]
    ],
    "field": "layers",
    "value": "1"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#window-vellum');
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
  const selected="back", listed=["front", "back"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"0",'subject reading before operation');
await clickRow(selected);same(await inspect(),originSheet,'dry review only');
  const proposal=sheet.locator('[data-diff="'+"face"+'"] [data-after]');
  same((await proposal.textContent()).trim(),"back",'predicted resulting field');
  await sheet.locator('[data-use]').click({force:true});
  same((await root.locator('.reading [data-field="'+"face"+'"]').textContent()).trim(),"back",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
