'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./gray-light.js');
const source = "32";
const option = "32";
assert.equal(String(calculate(source, option)), "#202020");
console.log("gray-light: public example OK");
