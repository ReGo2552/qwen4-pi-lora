'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./readers-theatre.js');
const source = "A: Go\nB: Wait";
const option = "a";
assert.equal(String(calculate(source, option)), "Go");
console.log("readers-theatre: public example OK");
