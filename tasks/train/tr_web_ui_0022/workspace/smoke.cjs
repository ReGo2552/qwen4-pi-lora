'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./spool-junction.js');
const source = "3 4";
const option = "0";
assert.equal(String(calculate(source, option)), "0");
console.log("spool-junction: public example OK");
