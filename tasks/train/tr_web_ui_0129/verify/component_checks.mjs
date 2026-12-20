const samples = [
  {
    "steps": [
      [
        "record",
        "reed"
      ],
      [
        "arm",
        "C"
      ],
      [
        "punch",
        ""
      ]
    ],
    "field": "loops",
    "value": "reed/-/-"
  },
  {
    "steps": [
      [
        "arm",
        "B"
      ],
      [
        "record",
        "oak"
      ],
      [
        "arm",
        "A"
      ],
      [
        "record",
        "bay"
      ],
      [
        "punch",
        ""
      ],
      [
        "punch",
        ""
      ]
    ],
    "field": "staged",
    "value": "-"
  },
  {
    "steps": [
      [
        "arm",
        "C"
      ],
      [
        "record",
        "ash"
      ],
      [
        "rewind",
        ""
      ],
      [
        "punch",
        ""
      ]
    ],
    "field": "loops",
    "value": "-/-/-"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#loop-labels');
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
    const base = await inspect(); await kind('one'); await drive(tail); const active=await inspect(); await kind('two'); same(await inspect(),base,'baseline view'); await drive(tail); same(await inspect(),base,'read-only'); await kind('two'); same(await inspect(),active,'live view');
  }
  await start.click({force:true});
  const sheet=root.locator('[data-sheet]');
  const clickRow=(k)=>sheet.locator('[data-row="'+k+'"]').click({force:true});
  const selected="bell", listed=["reed", "bell", "drum"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"available",'subject reading before operation');
await clickRow(selected);same(await sheet.locator('dialog[open]').isVisible(),true,'opened proposal');
  same(await inspect(),originSheet,'proposal did not mutate');await page.keyboard.press('Escape');
  await page.waitForFunction(()=>!document.querySelector('[data-sheet] dialog[open]'));
  same(await page.locator(':focus').getAttribute('data-row'),selected,'Escape restores row focus');
  await clickRow(selected);await sheet.locator('[data-accept]').click({force:true});
  same((await root.locator('.reading [data-field="'+"staged"+'"]').textContent()).trim(),"A:bell",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
