'use strict';
const assert=require('node:assert/strict');
const {getPlate}=require('./responsive-proof.js');
let p=getPlate('arch');
assert.equal(p.title,'Arch');
assert.match(decodeURIComponent(p.compact),/width="120" height="180"/);
assert.match(decodeURIComponent(p.wide),/width="240" height="120"/);
assert.notEqual(getPlate('arch').wide,getPlate('reed').wide);
console.log('responsive-proof: public example OK');
