'use strict';
// A textarea selection uses UTF-16 offsets, as does String.slice.
function enclose(text, start, end) {
  const marked=text.slice(start,end);
  const updated=text.replace(marked,'['+marked+']');
  return {value:updated, start:start+1, end:end+1};
}
if (typeof module!=='undefined') module.exports={enclose};
