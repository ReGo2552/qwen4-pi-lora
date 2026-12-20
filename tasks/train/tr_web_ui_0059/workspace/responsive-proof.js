'use strict';
const plates={reed:{title:'Reed',ink:'#478a70'},arch:{title:'Arch',ink:'#8c5354'}};
function variant(id,portrait) {
  const plate=plates[id],w=portrait?120:240,h=portrait?180:120;
  const figure=id==='reed'
    ? '<path d="M25 95Q54 30 95 18" fill="none" stroke="'+plate.ink+'" stroke-width="8"/>'
    : '<path d="M18 98V72A44 44 0 0 1 106 72V98Z" fill="'+plate.ink+'"/>';
  const svg='<svg xmlns="http://www.w3.org/2000/svg" width="'+w+'" height="'+h+'" viewBox="0 0 120 120">'
    +'<title>'+plate.title+'</title><rect width="120" height="120" fill="#efe9d4"/>'+figure+'</svg>';
  return 'data:image/svg+xml;charset=utf-8,'+encodeURIComponent(svg);
}
function getPlate(id) {
  const plate=plates[id];
  return {title:plate.title, compact:variant(id,false), wide:variant(id,false)};
}
if (typeof module!=='undefined') module.exports={getPlate};
