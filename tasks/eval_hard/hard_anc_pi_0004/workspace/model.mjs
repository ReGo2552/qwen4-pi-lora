export const DAY = 86400000;
export function object(x, label) {
  if (x === null || typeof x !== 'object' || Array.isArray(x)) {
    throw new TypeError(label + ' must be an object');
  }
  return x;
}
export function fields(x, allowed, label) {
  object(x, label);
  for (const key of Object.keys(x)) {
    if (!allowed.includes(key)) {
      throw new TypeError('unknown ' + label + ' field: ' + key);
    }
  }
}
export function code(x, label) {
  if (typeof x !== 'string' || x.length === 0 || x !== x.trim()) {
    throw new TypeError('invalid ' + label);
  }
  return x;
}
export function integer(x, min, max, label) {
  if (!Number.isSafeInteger(x) || x < min || x > max) {
    throw new RangeError('invalid ' + label);
  }
  return x;
}
export function offset(x) {
  return integer(x, -840, 840, 'offset in minutes');
}
export function dayOf(at, minutes) {
  integer(at, -8000000000000, 8000000000000, 'millisecond time');
  offset(minutes);
  return Math.trunc((at + minutes * 60000) / DAY);
}
export function station(x) {
  fields(x, ['id', 'name', 'offset'], 'station');
  return {
    id: code(x.id, 'station id'),
    name: code(x.name, 'station name'),
    offset: offset(x.offset)
  };
}
export function sample(x) {
  fields(x, ['id', 'station', 'channel', 'at', 'value', 'tags'], 'reading');
  if (!Number.isFinite(x.value) || Math.abs(x.value) > 1e8) {
    throw new RangeError('invalid reading value');
  }
  const tags = x.tags === undefined ? [] : x.tags;
  if (!Array.isArray(tags)) {
    throw new TypeError('tags must be an array');
  }
  return {
    id: code(x.id, 'reading id'),
    station: code(x.station, 'station id'),
    channel: code(x.channel, 'channel'),
    at: integer(x.at, -8000000000000, 8000000000000, 'millisecond time'),
    value: x.value,
    tags: [...new Set(tags.map(t => code(t, 'tag')))].sort(compare)
  };
}
export function compare(a, b) {
  return a < b ? -1 : a > b ? 1 : 0;
}
export function compareSample(a, b) {
  return a.at - b.at || compare(a.id, b.id);
}
export function cloneSample(x) {
  return {
    ...x,
    tags: [...x.tags]
  };
}
export function compareBucket(a, b) {
  return compare(a.station, b.station) || compare(a.channel, b.channel) || a.day - b.day;
}
export function bucketKey(station, channel, day) {
  return JSON.stringify([station, channel, day]);
}
export function location(s, minutes) {
  const day = dayOf(s.at, minutes);
  return {
    station: s.station,
    channel: s.channel,
    day
  };
}
export function kind(x) {
  object(x, 'change');
  if (typeof x.op !== 'string') {
    throw new TypeError('change requires op');
  }
  return x.op;
}
