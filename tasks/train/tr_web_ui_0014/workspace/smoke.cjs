'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./reed-alignment.js');
const source = "60";
const option = "0 12";
assert.equal(String(calculate(source, option)), "60,72");
console.log("reed-alignment: public example OK");
