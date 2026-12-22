export function prepare({offset,numbers,messages}) {
  const rows=numbers.map(n=>({raw:n,adjusted:n-offset,exact:"="+(n-offset)}));
  return {rows,messages};
}
