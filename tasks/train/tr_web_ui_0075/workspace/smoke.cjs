'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./crate-corridor.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), ".@.O.O.");
console.log("crate-corridor: public example OK");
