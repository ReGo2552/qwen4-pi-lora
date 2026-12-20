'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./dead-key.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "empty | -");
console.log("dead-key: public example OK");
