export function byCell(entries, cell, prior, again) {
  const choices = Object.keys(entries).filter((k) => entries[k].includes(cell));
  const same = choices.find((k) => k[0] === prior[0]);
  if (choices.length > 1) return choices.find((k) => k !== prior) ?? choices[0];
  return same ?? choices[0];
}
export function edit(word, cell, letters, key) {
  const i = word.indexOf(cell);
  if (/^[a-z]$/i.test(key)) {
    letters[cell] = key.toUpperCase();
    return word[Math.min(word.length - 1, i + 1)];
  }
  if (key === 'Backspace') {
    const target = cell;
    delete letters[target];
    return target;
  }
  return cell;
}
