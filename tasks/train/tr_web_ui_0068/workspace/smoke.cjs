'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./counter-tab.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "blank / closed");
console.log("counter-tab: public example OK");
