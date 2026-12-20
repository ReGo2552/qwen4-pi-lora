export function resolve(data, values, id) {
  const parent = new Map(data.nodes);
  let via = id;
  while (via !== null) {
    if (values[via] === 'on') return { value: values[via], origin: via };
    via = parent.get(via);
  }
  return { value: data.base ? 'on' : 'off', origin: 'default' };
}
export function delta(data, a, b) {
  return data.nodes.reduce(
    ([dirty, impact], [id]) => [
      dirty + Number((a[id] ?? 'inherit') !== (b[id] ?? 'inherit')),
      impact +
        Number(
          JSON.stringify(resolve(data, a, id)) !== JSON.stringify(resolve(data, b, id))
        )
    ],
    [0, 0]
  );
}
