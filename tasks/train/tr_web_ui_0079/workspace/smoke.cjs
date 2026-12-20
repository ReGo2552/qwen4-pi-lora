'use strict';
const assert=require('node:assert/strict');
const {describe}=require('./alt-projection.js');
assert.deepEqual(describe(false,'   '), {alternative:null,message:'Missing',locked:false});
assert.deepEqual(describe(true,'draft'), {alternative:'',message:'Decorative',locked:true});
assert.equal(describe(false,' Blue  mark ').alternative,'Blue  mark');
console.log('alt-projection: public example OK');
