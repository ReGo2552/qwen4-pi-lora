'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./foil-roll.js');
const source = "20";
const option = "0.1";
assert.equal(String(calculate(source, option)), "0.000 m");
console.log("foil-roll: public example OK");
