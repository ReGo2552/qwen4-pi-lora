const samples = [
  {
    "steps": [
      [
        "pass",
        "N"
      ],
      [
        "pass",
        "N"
      ],
      [
        "pass",
        "S"
      ],
      [
        "pass",
        "W"
      ],
      [
        "round",
        ""
      ]
    ],
    "field": "visits",
    "value": "1/0/0"
  },
  {
    "steps": [
      [
        "pass",
        "N"
      ],
      [
        "pass",
        "W"
      ],
      [
        "round",
        ""
      ],
      [
        "forget",
        "W"
      ],
      [
        "pass",
        "S"
      ],
      [
        "round",
        ""
      ]
    ],
    "field": "rounds",
    "value": "0"
  },
  {
    "steps": [
      [
        "pass",
        "N"
      ],
      [
        "pass",
        "S"
      ],
      [
        "pass",
        "W"
      ],
      [
        "round",
        ""
      ],
      [
        "round",
        ""
      ]
    ],
    "field": "rounds",
    "value": "1"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#seat-sweep');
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
    const staged = await inspect(); await kind('one'); await drive(tail); await kind('two'); same(await inspect(),staged,'restore stage'); await drive(tail); const edited = await inspect(); await kind('two'); same(await inspect(),edited,'consume stage');
  }
  await start.click({force:true});
  const sheet=root.locator('[data-sheet]');
  const clickRow=(k)=>sheet.locator('[data-row="'+k+'"]').click({force:true});
  const selected="S", listed=["N", "S", "W"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"0",'subject reading before operation');
const pin=k=>sheet.locator('[data-pin-row="'+k+'"]').click({force:true});await pin(listed[0]);await pin(listed[1]);await pin(listed[2]);
  same(JSON.stringify(await sheet.locator('[data-pins] li').evaluateAll(ns=>ns.map(n=>n.dataset.pinned))),JSON.stringify(listed.slice(1,3)),'two live comparison pins');
  await pin(listed[1]);same(await sheet.locator('[data-pins] li').count(),1,'pin toggles off');same(await inspect(),originSheet,'pinning is not an edit');await clickRow(selected);
  same((await root.locator('.reading [data-field="'+"visits"+'"]').textContent()).trim(),"0/1/0",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
