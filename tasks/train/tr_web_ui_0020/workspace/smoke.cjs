'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./bottle-notes.js');
const source = "40 90 60";
const option = "0";
assert.equal(String(calculate(source, option)), "60");
console.log("bottle-notes: public example OK");
