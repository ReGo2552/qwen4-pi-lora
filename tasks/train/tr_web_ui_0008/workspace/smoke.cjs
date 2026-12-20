'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./negative-strips.js');
const source = "..#..";
const option = "2";
assert.equal(String(calculate(source, option)), "2");
console.log("negative-strips: public example OK");
