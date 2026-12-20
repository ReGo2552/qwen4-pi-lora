'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./warp-pick.js');
const source = "1 2 1 4";
const option = "2";
assert.equal(String(calculate(source, option)), "·▲··");
console.log("warp-pick: public example OK");
