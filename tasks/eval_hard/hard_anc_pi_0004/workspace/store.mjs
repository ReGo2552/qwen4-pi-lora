import { Buckets } from './buckets.mjs';
import { cloneSample, compare, compareSample, code, fields, integer, kind, offset, sample, station } from './model.mjs';
import { summarize, tagCounts, moving, histogram } from './stats.mjs';
export class Notebook {
  constructor(stations = []) {
    this.sites = new Map();
    this.byID = new Map();
    this.buckets = new Buckets();
    for (const input of stations) {
      const site = station(input);
      if (this.sites.has(site.id)) {
        throw new Error('duplicate station ' + site.id);
      }
      this.sites.set(site.id, site);
    }
  }
  stations() {
    return [...this.sites.values()].sort((a, b) => compare(a.id, b.id)).map(x => ({
      ...x
    }));
  }
  get(id) {
    const row = this.byID.get(id);
    return row ? cloneSample(row) : null;
  }
  all() {
    return [...this.byID.values()].sort(compareSample).map(cloneSample);
  }
  findStation(id) {
    const site = this.sites.get(id);
    if (!site) {
      throw new Error('unknown station ' + id);
    }
    return site;
  }
  put(input) {
    const s = sample(input);
    const site = this.findStation(s.station);
    const prev = this.byID.get(s.id);
    if (prev) {
      this.buckets.drop(s, site.offset);
    }
    this.byID.set(s.id, s);
    this.buckets.put(s, site.offset);
    return prev ? cloneSample(prev) : null;
  }
  retract(id) {
    code(id, 'reading id');
    const prev = this.byID.get(id);
    if (!prev) {
      return false;
    }
    this.buckets.drop(prev, this.findStation(prev.station).offset);
    this.byID.delete(id);
    return true;
  }
  rezone(id, minutes) {
    const site = this.findStation(id);
    offset(minutes);
    if (minutes === site.offset) {
      return;
    }
    const rows = this.all().filter(s => s.station === id);
    site.offset = minutes;
    for (const s of rows) {
      this.buckets.put(s, minutes);
    }
  }
  coordinates(where = {}) {
    return this.buckets.list(this.query(where));
  }
  query(where = {}) {
    fields(where, ['station', 'channel', 'from', 'to', 'tag'], 'filter');
    if (where.station !== undefined) {
      this.findStation(where.station);
    }
    if (where.channel !== undefined) {
      code(where.channel, 'channel');
    }
    if (where.tag !== undefined) {
      code(where.tag, 'tag');
    }
    for (const k of ['from', 'to']) {
      if (where[k] !== undefined) {
        integer(where[k], -200000, 200000, 'day index');
      }
    }
    if (where.from !== undefined && where.to !== undefined && where.to < where.from) {
      throw new RangeError('reversed day range');
    }
    return {
      ...where
    };
  }
  rows(where = {}) {
    const f = this.query(where);
    let rows = this.buckets.rows(f, this.byID);
    if (f.tag !== undefined) {
      rows = rows.filter(s => s.tags.includes(f.tag));
    }
    return rows.map(cloneSample);
  }
  summary(where = {}) {
    return summarize(this.rows(where));
  }
  daily(where = {}) {
    const f = this.query(where);
    const out = [];
    for (const b of this.coordinates(f)) {
      const rows = this.rows({
        ...f,
        station: b.station,
        channel: b.channel,
        from: b.day,
        to: b.day + 1
      });
      if (rows.length) {
        out.push({
          ...b,
          ...summarize(rows)
        });
      }
    }
    return out;
  }
  tags(where = {}) {
    return tagCounts(this.rows(where));
  }
  rolling(width, where = {}) {
    return moving(this.rows(where), width);
  }
  hist(breaks, where = {}) {
    return histogram(this.rows(where), breaks);
  }
  fork() {
    const out = new Notebook(this.stations());
    for (const [id, s] of this.byID) {
      out.byID.set(id, cloneSample(s));
    }
    out.buckets = this.buckets.copy();
    return out;
  }
  apply(change) {
    switch (kind(change)) {
      case 'put':
        fields(change, ['op', 'reading'], 'put');
        return this.put(change.reading);
      case 'retract':
        fields(change, ['op', 'id'], 'retract');
        return this.retract(change.id);
      case 'rezone':
        fields(change, ['op', 'station', 'offset'], 'rezone');
        this.rezone(change.station, change.offset);
        return null;
      default:
        throw new Error('unknown change ' + change.op);
    }
  }
  batch(events) {
    if (!Array.isArray(events)) {
      throw new TypeError('expected changes array');
    }
    const next = this.fork();
    const results = events.map(x => next.apply(x));
    this.sites = next.sites;
    this.byID = next.byID;
    this.buckets = next.buckets;
    return results;
  }
}
