const samples = [
  {
    "steps": [
      [
        "word",
        "fo"
      ],
      [
        "word",
        "go"
      ],
      [
        "space",
        "wide"
      ],
      [
        "back",
        ""
      ],
      [
        "word",
        "up"
      ]
    ],
    "field": "proof",
    "value": "fo..up"
  },
  {
    "steps": [
      [
        "space",
        "wide"
      ],
      [
        "word",
        "dry"
      ],
      [
        "space",
        "wide"
      ],
      [
        "space",
        "thin"
      ],
      [
        "word",
        "ink"
      ]
    ],
    "field": "proof",
    "value": "dry.ink"
  },
  {
    "steps": [
      [
        "back",
        ""
      ],
      [
        "space",
        "thin"
      ],
      [
        "back",
        ""
      ]
    ],
    "field": "pending",
    "value": "thin"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#segment-proof');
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
  const selected="wide", listed=["thin", "wide"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"free",'subject reading before operation');
await clickRow(selected);same(await sheet.locator('dialog[open]').isVisible(),true,'opened proposal');
  same(await inspect(),originSheet,'proposal did not mutate');await page.keyboard.press('Escape');
  await page.waitForFunction(()=>!document.querySelector('[data-sheet] dialog[open]'));
  same(await page.locator(':focus').getAttribute('data-row'),selected,'Escape restores row focus');
  await clickRow(selected);await sheet.locator('[data-accept]').click({force:true});
  same((await root.locator('.reading [data-field="'+"pending"+'"]').textContent()).trim(),"wide",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
