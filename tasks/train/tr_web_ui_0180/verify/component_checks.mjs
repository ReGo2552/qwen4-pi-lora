const samples = [
  {
    "steps": [
      [
        "expected",
        "10"
      ],
      [
        "actual",
        "7"
      ],
      [
        "expected",
        "10"
      ],
      [
        "actual",
        "9"
      ]
    ],
    "field": "correction",
    "value": "2.0"
  },
  {
    "steps": [
      [
        "expected",
        "12"
      ],
      [
        "actual",
        "1"
      ],
      [
        "expected",
        "3"
      ],
      [
        "actual",
        "3"
      ],
      [
        "expected",
        "3"
      ],
      [
        "actual",
        "3"
      ],
      [
        "expected",
        "3"
      ],
      [
        "actual",
        "3"
      ]
    ],
    "field": "correction",
    "value": "0.0"
  },
  {
    "steps": [
      [
        "actual",
        "4"
      ],
      [
        "expected",
        "2"
      ],
      [
        "discard",
        ""
      ],
      [
        "actual",
        "0"
      ]
    ],
    "field": "correction",
    "value": "-"
  }
];
export async function run(page, { expect, viewport }) {
  const root = page.locator('#pinch-roller');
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
  const inspectButton=root.locator('#inspect'); await inspectButton.click({force:true}); const dialog=root.locator('dialog[open]'); const copy=await dialog.locator('dd').allTextContents(); const live=await root.locator('.reading [data-field]').allTextContents(); same(JSON.stringify(copy),JSON.stringify(live),'current dialog snapshot'); await dialog.getByRole('button').click({force:true}); await page.waitForFunction(()=>!document.querySelector('dialog[open]')); same(await page.locator(':focus').getAttribute('id'),'inspect','return keyboard focus');
  const sizes = await root.evaluate(el => [el.scrollWidth, el.clientWidth]);
  expect.ok(sizes[0] <= sizes[1]+1,'no clipped controls after use');
}
