import assert from 'node:assert/strict';
import { pathToFileURL } from 'node:url';
import { resolve } from 'node:path';
const load = f => import(pathToFileURL(resolve(process.cwd(), f)).href);
const {
  Notebook
} = await load('store.mjs');
const {
  readSnapshot,
  writeSnapshot
} = await load('files.mjs');
const {
  trend,
  coverage,
  gaps
} = await load('reports.mjs');
const {
  execute
} = await load('cli.mjs');
const {
  DAY
} = await load('model.mjs');
const base = () => new Notebook([{
  id: 'A',
  name: 'West',
  offset: 0
}, {
  id: 'B',
  name: 'East',
  offset: 60
}]);
const s = (id, station, channel, at, value, tags = []) => ({
  id,
  station,
  channel,
  at,
  value,
  tags
});
function comp(b, from, to) {
  const flat = b.all();
  const ss = new Map(b.stations().map(x => [x.id, x.offset]));
  function day(x) {
    return Math.floor((x.at + ss.get(x.station) * 60000) / 86400000);
  }
  for (const st of ['A', 'B']) for (const ch of ['t', 'u']) {
    const rows = flat.filter(x => x.station === st && x.channel === ch && day(x) >= from && day(x) < to);
    const got = b.rows({
      station: st,
      channel: ch,
      from,
      to
    });
    assert.deepEqual(got, rows, 'unindexed oracle ' + st + ch + from);
    const values = rows.map(x => x.value).sort((a, b) => a - b),
      n = values.length;
    const counts = b.summary({
      station: st,
      channel: ch,
      from,
      to
    });
    assert.equal(counts.count, n);
    assert.equal(counts.median, n ? (values[Math.floor((n - 1) / 2)] + values[Math.floor(n / 2)]) / 2 : null);
    const days = [...new Set(rows.map(day))].sort((a, b) => a - b);
    assert.deepEqual(b.coordinates({
      station: st,
      channel: ch,
      from,
      to
    }).map(c => c.day), days, 'empty/obsolete buckets');
  }
}
const book = base();
for (const r of [s('one', 'A', 't', -1, 2), s('two', 'A', 't', -1, 10), s('three', 'A', 't', -2, 100), s('four', 'A', 't', -2, 11), s('b', 'B', 'u', DAY - 1, 8)]) {
  book.put(r);
}
comp(book, -1, 2);
const old = book.put(s('one', 'B', 'u', -DAY - 1, 7, ['wet', 'wet']));
assert.equal(old.station, 'A');
old.tags.push('alien');
comp(book, -3, 3);
book.rezone('B', -120);
comp(book, -3, 3);
assert.equal(book.retract('three'), true);
assert.equal(book.retract('three'), false);
comp(book, -3, 3);
const back = readSnapshot(writeSnapshot(book));
assert.deepEqual(back.daily(), book.daily());
assert.deepEqual(coverage(back), coverage(book));
assert.deepEqual(trend(back), trend(book));
assert.deepEqual(gaps(book, 'A', 't', -2, 2), [{
  from: -2,
  to: -1
}, {
  from: 0,
  to: 2
}]);
const before = writeSnapshot(book);
const coords = book.coordinates();
assert.throws(() => book.batch([{
  op: 'rezone',
  station: 'A',
  offset: 720
}, {
  op: 'put',
  reading: s('bad', 'missing', 't', 0, 1)
}]));
assert.deepEqual(writeSnapshot(book), before);
assert.deepEqual(book.coordinates(), coords);
assert.deepEqual(execute({
  op: 'daily',
  snapshot: before
}), book.daily());
const b = base();
let n = 341;
const rnd = m => {
  n = n * 48271 % 2147483647;
  return n % m;
};
for (let k = 0; k < 110; k++) {
  const op = rnd(7),
    id = 'r' + rnd(13),
    st = rnd(2) ? 'A' : 'B',
    ch = rnd(2) ? 'u' : 't';
  if (op === 0) {
    b.retract(id);
  } else if (op === 1) {
    b.rezone(st, [-600, 0, 60, 720][rnd(4)]);
  } else {
    b.put(s(id, st, ch, (rnd(7) - 3) * DAY + rnd(3) - 1, [2, 100, 11, -4, 30][rnd(5)]));
  }
  comp(b, -4, 4);
  if (k % 7 === 0) {
    comp(b, -1, 1);
  }
}
assert.deepEqual(b.daily(), readSnapshot(writeSnapshot(b)).daily());
/* stdin CLI */
const doc = {
  op: 'daily',
  snapshot: before
};
const listed = book.daily();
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
