export function calculate(windows){
  return windows.map(window=>{
    let weights=0,alpha=0,luma=0;
    for(const [w,g,a] of window){
      weights+=w;alpha+=w*a;luma+=w*g*255;
    }
    return [alpha?Math.round(luma/alpha):0,Math.round(alpha/weights)];
  });
}
