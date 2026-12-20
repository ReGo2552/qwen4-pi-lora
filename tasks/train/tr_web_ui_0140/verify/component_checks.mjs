const samples = [
  {
    "steps": [
      [
        "cross",
        ""
      ],
      [
        "move",
        "4"
      ],
      [
        "cross",
        ""
      ],
      [
        "move",
        "-2"
      ],
      [
        "snap",
        ""
      ]
    ],
    "field": "reading",
    "value": "0/0"
  },
  {
    "steps": [
      [
        "axis",
        "v"
      ],
      [
        "move",
        "4"
      ],
      [
        "cross",
        ""
      ],
      [
        "axis",
        "u"
      ],
      [
        "move",
        "5"
      ],
      [
        "axis",
        "v"
      ],
      [
        "move",
        "-1"
      ],
      [
        "cross",
        ""
      ],
      [
        "move",
        "2"
      ],
      [
        "snap",
        ""
      ]
    ],
    "field": "reading",
    "value": "5/3"
  },
  {
    "steps": [
      [
        "cross",
        ""
      ],
      [
        "cross",
        ""
      ],
      [
        "move",
        "-5"
      ],
      [
        "move",
        "-5"
      ],
      [
        "cross",
        ""
      ]
    ],
    "field": "points",
    "value": "0:0 -5:0"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#witness-marks');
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
  const selected="2", listed=["-1", "2", "3"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"2",'subject reading before operation');
const count=sheet.locator('[data-repeat="'+selected+'"]');
  await count.fill('0');await clickRow(selected);same(await inspect(),originSheet,'reject invalid cell');
  await count.fill('2');same(await sheet.locator('[data-repeat="'+listed[0]+'"]').inputValue(),'1','independent cell values');
  await clickRow(selected);
  same((await root.locator('.reading [data-field="'+"reading"+'"]').textContent()).trim(),"4/0",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
