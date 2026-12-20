export function compare(data, left, right) {
  const x = new Map(data[left]),
    y = new Map(data[right]);
  return [...new Set([...x.keys(), ...y.keys()])].sort().map((key) => {
    const before = x.get(key),
      after = y.get(key);
    const kind = !before ? 'add' : !after ? 'drop' : before === after ? 'same' : 'edit';
    return { key, kind, before, after };
  });
}
export const slot = (a, b, k) => JSON.stringify([[a, b].sort(), k]);
