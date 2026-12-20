'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./reed-tie.js');
const source = [];
const option = "1";
assert.equal(String(calculate(source, option)), "rest");
console.log("reed-tie: public example OK");
