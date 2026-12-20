const owns = (object,name) => Object.prototype.hasOwnProperty.call(object,name);

function entry(book,name) {
  if (!owns(book,name)) throw new RangeError('unknown command: '+name);
  return book[name];
}

export function listCommands(book) {
  return Object.keys(book).sort();
}

export function describeCommand(book,name) {
  const operation=entry(book,name);
  return {name,title:operation.title,fields:[...operation.fields]};
}

export function sampleFor(book,name) {
  return structuredClone(entry(book,name).example);
}

export function evaluate(book,name,input) {
  const operation=entry(book,name);
  if (!input || typeof input!=='object' || Array.isArray(input)) {
    throw new TypeError('expected a JSON object for '+name);
  }
  for (const field of operation.fields) {
    if (!owns(input,field)) throw new TypeError('missing field: '+field);
  }
  return operation.apply(input);
}
