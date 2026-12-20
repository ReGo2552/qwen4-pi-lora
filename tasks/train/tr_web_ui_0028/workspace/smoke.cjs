'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./brians-lamp.js');
const source = [];
const option = "codes";
assert.equal(String(calculate(source, option)), "none");
console.log("brians-lamp: public example OK");
