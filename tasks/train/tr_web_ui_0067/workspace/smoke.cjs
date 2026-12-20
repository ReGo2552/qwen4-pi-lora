'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./postcard-orientation.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "front N");
console.log("postcard-orientation: public example OK");
