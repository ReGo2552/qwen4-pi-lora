// Лучи зеркального лабиринта: the diagram follows a committed sample; edits to the draft do not repaint it.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function projectMarks(record) {
  const {a,b,answer}=record;
  const g=a.split("/"),[rr,cc,heading]=words(b);let r=+rr,c=+cc,d="URDL".indexOf(heading);const marks=[],seen=new Set();while(g[r]?.[c]!==undefined&&!seen.has([r,c,d].join())){seen.add([r,c,d].join());const before=d,mirror=g[r][c];if(mirror==="L")d=[1,0,3,2][d];else if(mirror==="B")d=[3,2,1,0][d];marks.push([c,r,"URDL"[d]]);r+=[-1,0,1,0][d];c+=[0,1,0,-1][d];}return marks;
}

export function paintMarks(figure,record) {
  const marks=projectMarks(record);
  const namespace='http://www.w3.org/2000/svg';
  function svgNode(name,attrs) {
    const node=document.createElementNS(namespace,name);
    for(const [key,value] of Object.entries(attrs))node.setAttribute(key,String(value));
    return node;
  }
  const svg=figure.querySelector('svg');
  const label=figure.querySelector('output');
  const xValues=marks.map(row=>Number(row[0]));
  const yValues=marks.map(row=>Number(row[1]));
  const xmin=Math.min(0,...xValues),xmax=Math.max(1,...xValues);
  const ymin=Math.min(0,...yValues),ymax=Math.max(1,...yValues);
  const X=value=>24+(value-xmin)/(xmax-xmin)*312;
  const Y=value=>22+(value-ymin)/(ymax-ymin)*108;
  const canvas=document.createDocumentFragment();
  canvas.append(svgNode('path',{
    d:'M24 '+Y(0)+' H336 M'+X(0)+' 14 V138',
    stroke:'currentColor',opacity:'.35',fill:'none'
  }));
  const items=[];
  let selected=0;
  function choose(index,focus) {
    selected=index;
    for(const [i,node] of items.entries()) {
      node.setAttribute('tabindex',i===index?'0':'-1');
      node.setAttribute('aria-pressed',String(i===index));
      node.setAttribute('opacity',i===index?'1':'.7');
    }
    const [x,y,text]=marks[index];
    label.value=text+' @ '+x+','+y;
    if(focus)items[index].focus();
  }
  const style='path';
  let previous=null;
  for(const [i,mark] of marks.entries()) {
    const [x,y,text,cut]=mark, cx=X(x),cy=Y(y);
    if((style==='path'||style==='profile') && previous && !cut) {
      canvas.append(svgNode('line',{
        x1:previous[0],y1:previous[1],x2:cx,y2:cy,stroke:'currentColor','stroke-width':2
      }));
    }
    if(style==='bars'){
      canvas.append(svgNode('line',{
        x1:cx,x2:cx,y1:Y(0),y2:cy,stroke:'currentColor','stroke-width':6,opacity:'.36'
      }));
    }
    const node=svgNode('g',{
      role:'button','aria-label':text+' at '+x+','+y,
      'data-x':x,'data-y':y,'data-legend':text
    });
    const symbol=style==='grid' ?
      svgNode('rect',{x:cx-6,y:cy-6,width:12,height:12,rx:2,fill:'currentColor'}):
      svgNode('circle',{cx,cy,r:5,fill:'currentColor'});
    const caption=svgNode('text',{x:cx+6,y:cy-6,'font-size':8,'aria-hidden':'true'});
    caption.textContent=String(text);
    node.append(symbol,caption);
    node.addEventListener('click',()=>choose(i,true));
    node.addEventListener('keydown',event=>{
      const lookup={ArrowLeft:(selected+items.length-1)%items.length,
        ArrowRight:(selected+1)%items.length,Home:0,End:items.length-1};
      if(!Object.hasOwn(lookup,event.key))return;
      event.preventDefault();
      choose(lookup[event.key],true);
    });
    items.push(node);
    canvas.append(node);
    previous=[cx,cy];
  }
  svg.replaceChildren(canvas);
  if(items.length)choose(0,false);
  else label.value='—';
}
