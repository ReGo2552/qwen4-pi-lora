'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./pattern-projection.js');
const source = [];
const option = "rows";
assert.equal(String(calculate(source, option)), ". / . / . / .");
console.log("pattern-projection: public example OK");
