'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./vernier-notebook.js');
const source = "3";
const option = "2";
assert.equal(String(calculate(source, option)), "3.10 mm");
console.log("vernier-notebook: public example OK");
