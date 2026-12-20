import assert from 'node:assert/strict';
import { pathToFileURL } from 'node:url';
import { resolve } from 'node:path';
const load = f => import(pathToFileURL(resolve(process.cwd(), f)).href);
const {
  Listing
} = await load('catalog.mjs');
const {
  document
} = await load('format.mjs');
const {
  execute
} = await load('cli.mjs');
const ids = xs => xs.map(x => x.id);
const r = (id, title, year, rating = null, section = null, tags = []) => ({
  id,
  title,
  year,
  rating,
  section,
  tags
});
const q = {
  sort: [{
    field: 'year',
    dir: 'desc'
  }, {
    field: 'title',
    dir: 'asc'
  }]
};
const bk = new Listing([r('z', ' lamp ', 2001), r('a', 'Lamp', 2001), r('k', 'Lemon', 2001), r('u', 'Arc', null), r('x', 'Zinc', 1990), r('b', 'lamp', 2001), r('c', 'A', 2002)]);
const want = ['c', 'a', 'b', 'z', 'k', 'x', 'u'];
assert.deepEqual(ids(bk.search(q)), want);
const pg = bk.page(q, {
  limit: 2
});
assert.deepEqual(ids(pg.items), want.slice(0, 2));
assert.equal(pg.total, 7);
assert.equal(pg.prev, null);
const p2 = bk.page(q, {
  after: pg.next,
  limit: 2
});
assert.deepEqual(ids(p2.items), ['b', 'z']);
assert.deepEqual(ids(bk.page(q, {
  before: p2.prev,
  limit: 2
}).items), ['c', 'a']);
assert.deepEqual(execute({
  catalog: document(bk),
  op: 'page',
  query: q,
  paging: {
    limit: 2
  }
}), pg);
assert.throws(() => bk.page({
  ...q,
  text: 'lamp'
}, {
  after: pg.next
}));
assert.throws(() => bk.page({
  sort: [{
    field: 'year',
    dir: 'asc'
  }, {
    field: 'title'
  }]
}, {
  after: pg.next
}));
assert.throws(() => bk.page(q, {
  before: p2.prev,
  after: pg.next
}));
assert.throws(() => bk.page(q, {
  after: 'not a cursor'
}));
bk.remove('a');
bk.add(r('D', 'lamp', 2001));
bk.add(r('d', 'lamp', 2001));
assert.deepEqual(ids(bk.page(q, {
  after: pg.next,
  limit: 3
}).items), ['b', 'd', 'z']);
bk.update('b', {
  year: 2020
});
assert.deepEqual(ids(bk.page(q, {
  after: pg.next,
  limit: 3
}).items), ['d', 'z', 'k']);
assert.deepEqual(ids(bk.page(q, {
  before: p2.prev,
  limit: 8
}).items), ['b', 'c', 'D']);
const end = bk.page(q, {
  after: pg.next,
  limit: 99
});
assert.equal(end.next, null);
const many = new Listing();
for (let i = 89; i >= 0; i--) {
  const tags = i % 2 ? ['Blue', 'raw'] : ['blue'];
  many.add(r('ID' + String(i).padStart(2, '0'), ['a', 'A', 'xi', 'Z'][i % 4], i % 5 === 0 ? null : 1990 + i % 3, i % 4 === 0 ? null : i % 11 / 2, i % 7 === 0 ? null : ['east', ' WEST '][i % 2], tags));
}
const canon = q => ({
  text: '',
  tags: ['BLUE', 'blue'],
  statuses: ['listed', 'listed'],
  ...q
});
for (const field of ['title', 'year', 'rating', 'section']) for (const dir of ['asc', 'desc']) {
  const sort = [{
    field,
    dir
  }, ...(field === 'rating' ? [] : [{
    field: 'rating',
    dir: 'desc'
  }])];
  const q1 = canon({
    sort
  });
  const q2 = {
    statuses: ['listed'],
    sort,
    tags: ['blue']
  };
  const clean = x => typeof x === 'string' ? x.trim().toLowerCase() : x;
  const cmp = (a, b) => a < b ? -1 : a > b ? 1 : 0;
  const key = (a, b) => {
    for (const {
      field,
      dir
    } of sort) {
      const x = clean(a[field]),
        y = clean(b[field]);
      if (x === y) {
        continue;
      }
      if (x === null) {
        return 1;
      }
      if (y === null) {
        return -1;
      }
      return (dir === 'desc' ? -1 : 1) * cmp(x, y);
    }
    return cmp(a.id, b.id);
  };
  const expected = many.entries().sort(key).map(x => x.id);
  let after = null,
    pages = [],
    seen = [];
  for (let i = 0; i < 30; i++) {
    const page = many.page(i % 2 ? q2 : q1, {
      after,
      limit: 7
    });
    assert.equal(page.total, 90);
    pages.push(page);
    seen.push(...ids(page.items));
    after = page.next;
    if (!after) {
      break;
    }
  }
  assert.deepEqual(seen, expected);
  for (let i = 1; i < pages.length; i++) {
    const prev = many.page(q2, {
      before: pages[i].prev,
      limit: 7
    });
    assert.deepEqual(ids(prev.items), ids(pages[i - 1].items));
  }
}
const empty = many.page({
  text: 'nobody'
}, {
  limit: 4
});
assert.deepEqual(empty, {
  items: [],
  total: 0,
  prev: null,
  next: null
});
/* stdin CLI */
const doc = {
  op: 'page',
  catalog: document(bk),
  query: q,
  paging: {
    limit: 3
  }
};
const listed = bk.page(q, {
  limit: 3
});
const {
  spawnSync
} = await import('node:child_process');
const cli = spawnSync(process.execPath, ['cli.mjs'], {
  input: JSON.stringify(doc),
  encoding: 'utf8',
  timeout: 10000
});
assert.equal(cli.status, 0, cli.stderr);
assert.deepEqual(JSON.parse(cli.stdout), listed);
