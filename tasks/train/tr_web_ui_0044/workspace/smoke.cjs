'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./cutout-platen.js');
const source = [];
const option = "2";
assert.equal(String(calculate(source, option)), "16");
console.log("cutout-platen: public example OK");
