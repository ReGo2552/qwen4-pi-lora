export function calculate({x,y,rx,ry,c,s,mx,my,large,sweep}) {
  const sign=large===sweep ? 1 : -1;
  const numerator=rx*rx*ry*ry-rx*rx*y*y-ry*ry*x*x;
  const denominator=rx*rx*y*y+ry*ry*x*x;
  const scale=sign*Math.sqrt(Math.max(0,numerator/denominator));
  const cx=scale*rx*y/ry,cy=-scale*ry*x/rx;
  const round=v=>Math.round(v*1e5)/1e5;
  return {center:[round(c*cx-s*cy+mx),round(s*cx+c*cy+my)],radii:[round(rx),round(ry)]};
}
