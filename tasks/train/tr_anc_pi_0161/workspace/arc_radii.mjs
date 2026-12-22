export function prepare(input) {
  const [x0,y0]=input.from, [x1,y1]=input.to;
  const angle=input.phi*Math.PI/180;
  const c=Math.cos(angle),s=Math.sin(angle);
  const x=c*(x0-x1)/2+s*(y0-y1)/2;
  const y=-s*(x0-x1)/2+c*(y0-y1)/2;
  let [rx,ry]=input.radii.map(Math.abs);
  const lambda=(x/rx)**2+(y/ry)**2;
  if (lambda>1) { const factor=Math.sqrt(lambda); rx*=factor; }
  return {x,y,rx,ry,c,s,mx:(x0+x1)/2,my:(y0+y1)/2,large:input.large,sweep:input.sweep};
}
