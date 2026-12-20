import { bucketKey, compareBucket, compareSample, location } from './model.mjs';
export class Buckets {
  constructor() {
    this.items = new Map();
  }
  put(s, minutes) {
    const coord = location(s, minutes);
    const key = bucketKey(coord.station, coord.channel, coord.day);
    let b = this.items.get(key);
    if (!b) {
      b = {
        ...coord,
        ids: new Set()
      };
      this.items.set(key, b);
    }
    b.ids.add(s.id);
  }
  drop(s, minutes) {
    const p = location(s, minutes);
    const key = bucketKey(p.station, p.channel, p.day);
    const b = this.items.get(key);
    if (!b) {
      return false;
    }
    const found = b.ids.delete(s.id);
    if (this.items.size === 0) {
      this.items.delete(key);
    }
    return found;
  }
  at(station, channel, day) {
    const b = this.items.get(bucketKey(station, channel, day));
    return b ? [...b.ids] : [];
  }
  list(where = {}) {
    const out = [];
    for (const v of this.items.values()) {
      if (where.station !== undefined && where.station !== v.station) {
        continue;
      }
      if (where.channel !== undefined && where.channel !== v.channel) {
        continue;
      }
      if (where.from !== undefined && v.day < where.from) {
        continue;
      }
      if (where.to !== undefined && v.day >= where.to) {
        continue;
      }
      out.push({
        station: v.station,
        channel: v.channel,
        day: v.day
      });
    }
    return out.sort(compareBucket);
  }
  rows(where, byID) {
    const out = [];
    for (const b of this.list(where)) {
      for (const id of this.at(b.station, b.channel, b.day)) {
        const row = byID.get(id);
        if (row) {
          out.push(row);
        }
      }
    }
    return out.sort(compareSample);
  }
  copy() {
    const c = new Buckets();
    for (const [key, b] of this.items) {
      c.items.set(key, {
        ...b,
        ids: new Set(b.ids)
      });
    }
    return c;
  }
}
