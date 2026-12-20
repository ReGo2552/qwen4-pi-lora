const samples = [
  {
    "steps": [
      [
        "compare",
        ""
      ],
      [
        "swap",
        "fog"
      ],
      [
        "pick",
        "fog"
      ]
    ],
    "field": "gap",
    "value": "4"
  },
  {
    "steps": [
      [
        "pick",
        "fog"
      ],
      [
        "sharpen",
        ""
      ],
      [
        "sharpen",
        ""
      ],
      [
        "sharpen",
        ""
      ]
    ],
    "field": "length",
    "value": "2"
  },
  {
    "steps": [
      [
        "pick",
        "clay"
      ],
      [
        "compare",
        ""
      ],
      [
        "pick",
        "moss"
      ],
      [
        "sharpen",
        ""
      ]
    ],
    "field": "gap",
    "value": "1"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#pencil-bank');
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
  const selected="clay", listed=["moss", "clay", "fog"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"6",'subject reading before operation');
await clickRow(selected);same(await inspect(),originSheet,'dry review only');
  const proposal=sheet.locator('[data-diff="'+"picked"+'"] [data-after]');
  same((await proposal.textContent()).trim(),"clay",'predicted resulting field');
  await sheet.locator('[data-use]').click({force:true});
  same((await root.locator('.reading [data-field="'+"picked"+'"]').textContent()).trim(),"clay",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
