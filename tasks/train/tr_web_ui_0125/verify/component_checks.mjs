const samples = [
  {
    "steps": [
      [
        "deal",
        "AAB"
      ],
      [
        "choose",
        "3"
      ],
      [
        "reveal",
        ""
      ],
      [
        "reveal",
        ""
      ]
    ],
    "field": "score",
    "value": "1/1"
  },
  {
    "steps": [
      [
        "deal",
        "BAA"
      ],
      [
        "choose",
        "2"
      ],
      [
        "deal",
        "ABA"
      ],
      [
        "reveal",
        ""
      ],
      [
        "choose",
        "1"
      ]
    ],
    "field": "verdict",
    "value": "miss"
  },
  {
    "steps": [
      [
        "deal",
        "BAB"
      ],
      [
        "reveal",
        ""
      ],
      [
        "choose",
        "2"
      ],
      [
        "reveal",
        ""
      ],
      [
        "deal",
        "ABB"
      ],
      [
        "choose",
        "1"
      ],
      [
        "reveal",
        ""
      ]
    ],
    "field": "score",
    "value": "2/2"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#blind-flight');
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
  await start.click({force:true}); await drive(["deal", "ABA"]);
  const sheet=root.locator('[data-sheet]');
  const clickRow=(k)=>sheet.locator('[data-row="'+k+'"]').click({force:true});
  const selected="2", listed=["1", "2", "3"];
  const originSheet=await inspect();
const picker=sheet.locator('[data-pick]');
  await picker.selectOption(selected);await sheet.locator('[data-remember]').click({force:true});
  await picker.selectOption(listed[0]);await page.reload();same(await picker.inputValue(),selected,'only explicitly saved row survives');
  await drive(["deal", "ABA"]);await sheet.locator('[data-use]').click({force:true});
  same((await root.locator('.reading [data-field="'+"guess"+'"]').textContent()).trim(),"2",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
