'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./patch-atlas.js');
const source = [];
const option = "ink";
assert.equal(String(calculate(source, option)), "0");
console.log("patch-atlas: public example OK");
