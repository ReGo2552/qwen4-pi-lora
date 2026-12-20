'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./slant-run.js');
const source = [];
const option = "falling";
assert.equal(String(calculate(source, option)), "0");
console.log("slant-run: public example OK");
