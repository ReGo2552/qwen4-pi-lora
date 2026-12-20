'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./marimba-canon.js');
const source = "x.x";
const option = "0";
assert.equal(String(calculate(source, option)), "1,3");
console.log("marimba-canon: public example OK");
