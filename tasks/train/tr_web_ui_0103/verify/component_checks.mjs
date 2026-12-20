const samples = [
  {
    "steps": [
      [
        "shade",
        ""
      ],
      [
        "expose",
        "3"
      ],
      [
        "expose",
        "1"
      ],
      [
        "seal",
        ""
      ]
    ],
    "field": "frames",
    "value": "4/1"
  },
  {
    "steps": [
      [
        "seal",
        ""
      ],
      [
        "expose",
        "4"
      ],
      [
        "shade",
        ""
      ],
      [
        "expose",
        "2"
      ],
      [
        "seal",
        ""
      ],
      [
        "expose",
        "1"
      ],
      [
        "seal",
        ""
      ]
    ],
    "field": "frames",
    "value": "6/5 1/0"
  },
  {
    "steps": [
      [
        "expose",
        "13"
      ],
      [
        "seal",
        ""
      ]
    ],
    "field": "frames",
    "value": "-"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#moth-lamp');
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
  const selected="3", listed=["1", "3", "7", "12"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"3",'subject reading before operation');
const count=sheet.locator('[data-repeat="'+selected+'"]');
  await count.fill('0');await clickRow(selected);same(await inspect(),originSheet,'reject invalid cell');
  await count.fill('2');same(await sheet.locator('[data-repeat="'+listed[0]+'"]').inputValue(),'1','independent cell values');
  await clickRow(selected);
  same((await root.locator('.reading [data-field="'+"open"+'"]').textContent()).trim(),"6/6",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
