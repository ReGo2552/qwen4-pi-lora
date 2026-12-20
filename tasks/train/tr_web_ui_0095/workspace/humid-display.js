'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const t=Number(source),rh=Number(setting);if(!source||!setting||t< -40||t>50||rh<=0||rh>100)return 'invalid';
  const g=Math.log10(rh/100)+17.62*t/(243.12+t),dew=243.12*g/(17.62-g);
  return (Math.abs(dew)<0.05?0:dew).toFixed(1)+' °C';
}

if (typeof module !== 'undefined') module.exports = { calculate };
