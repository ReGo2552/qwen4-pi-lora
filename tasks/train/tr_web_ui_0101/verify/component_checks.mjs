const samples = [
  {
    "steps": [
      [
        "nudge",
        "3"
      ],
      [
        "mirror",
        ""
      ]
    ],
    "field": "marks",
    "value": "AV:3 VA:-3"
  },
  {
    "steps": [
      [
        "nudge",
        "4"
      ],
      [
        "nudge",
        "4"
      ],
      [
        "nudge",
        "4"
      ],
      [
        "pair",
        "VA"
      ],
      [
        "nudge",
        "-2"
      ],
      [
        "mirror",
        ""
      ]
    ],
    "field": "marks",
    "value": "AV:2 VA:-2"
  },
  {
    "steps": [
      [
        "pair",
        "AA"
      ],
      [
        "nudge",
        "-4"
      ],
      [
        "mirror",
        ""
      ],
      [
        "pair",
        "bad"
      ]
    ],
    "field": "pair",
    "value": "AA"
  },
  {
    "steps": [
      [
        "nudge",
        "1"
      ],
      [
        "nudge",
        "-1"
      ],
      [
        "mirror",
        ""
      ]
    ],
    "field": "marks",
    "value": "-"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#letterfit');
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
  const selected="VA", listed=["AV", "VA", "AA", "TO"];
  const originSheet=await inspect();
  same((await sheet.locator('[data-detail="'+selected+'"]').textContent()).trim(),"0",'subject reading before operation');
const firstKey=sheet.locator('[data-row]').first();await firstKey.focus();await page.keyboard.press('End');
  same(await page.locator(':focus').getAttribute('data-row'),listed.at(-1),'End reaches last row');
  await page.keyboard.press('ArrowDown');same(await page.locator(':focus').getAttribute('data-row'),listed[0],'ArrowDown wraps');
  for(let n=0;n<listed.indexOf(selected);n++) await page.keyboard.press('ArrowDown');
  same(await sheet.locator('[tabindex="0"]').count(),1,'one row tab stop');same(await inspect(),originSheet,'navigation is not activation');await page.keyboard.press('Enter');
  same((await root.locator('.reading [data-field="'+"pair"+'"]').textContent()).trim(),"VA",'subject-specific row operation');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
