'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./marble-machine.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "2:0:0");
console.log("marble-machine: public example OK");
