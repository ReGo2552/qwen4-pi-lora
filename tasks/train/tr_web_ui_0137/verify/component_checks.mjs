const samples = [
  {
    "steps": [
      [
        "stroke",
        ""
      ],
      [
        "pause",
        ""
      ],
      [
        "pause",
        ""
      ]
    ],
    "field": "trace",
    "value": "s|"
  },
  {
    "steps": [
      [
        "stroke",
        ""
      ],
      [
        "stroke",
        ""
      ],
      [
        "stroke",
        ""
      ],
      [
        "stroke",
        ""
      ],
      [
        "stroke",
        ""
      ],
      [
        "stroke",
        ""
      ],
      [
        "stroke",
        ""
      ],
      [
        "fill",
        "s"
      ],
      [
        "stroke",
        ""
      ]
    ],
    "field": "trace",
    "value": "stststs"
  },
  {
    "steps": [
      [
        "pause",
        ""
      ],
      [
        "fill",
        "s"
      ],
      [
        "stroke",
        ""
      ]
    ],
    "field": "ink",
    "value": "2/3"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#score-quills');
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
    const a = await inspect(); await kind('one'); same(await inspect(),origin,'open second copy'); await drive(tail); const b = await inspect(); await kind('two'); same(await inspect(),a,'first copy'); await kind('two'); same(await inspect(),b,'second copy');
  }
  await start.click({force:true});
  const sheet=root.locator('[data-sheet]');
  const clickRow=(k)=>sheet.locator('[data-row="'+k+'"]').click({force:true});
  const selected="pause", listed=["stroke", "pause"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"0",'subject reading before operation');
await clickRow(listed[0]);await clickRow(selected);
  same(JSON.stringify(await sheet.locator('[data-queue] li').allTextContents()),JSON.stringify([listed[0],selected]),'FIFO preview');
  same(await inspect(),originSheet,'staging does not change model');await sheet.locator('[data-run]').click({force:true});
  same(await sheet.locator('[data-queue] li').count(),0,'consumed queue');
  same((await root.locator('.reading [data-field="'+"trace"+'"]').textContent()).trim(),"s|",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
