export function valid(a, b, n) {
  if (a.trim() === '' || b.trim() === '') return false;
  const x = Number(a),
    y = Number(b);
  return Number.isInteger(x) && Number.isInteger(y) && x >= 0 && x < y && y <= n;
}
export function split(text, marks) {
  const result = [];
  for (let i = 0; i < text.length; i++) {
    const tags = Object.keys(marks)
      .filter((k) => marks[k][0] <= i && i <= marks[k][1])
      .join(' ');
    if (result.length && result.at(-1).tags === tags) result.at(-1).s += text[i];
    else result.push({ s: text[i], tags });
  }
  return result;
}
