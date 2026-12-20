'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./sowing-tray.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "1 1 1 1 1 1 / 0");
assert.equal(String(calculate([["sow", "3"]], "")), "1 1 0 2 1 1 / 0");
console.log("sowing-tray: public example OK");
