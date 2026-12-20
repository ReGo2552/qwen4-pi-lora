'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./bead-abacus.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "00 ones");
console.log("bead-abacus: public example OK");
