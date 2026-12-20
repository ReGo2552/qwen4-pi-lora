'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./braille-slate.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "- | 0");
console.log("braille-slate: public example OK");
