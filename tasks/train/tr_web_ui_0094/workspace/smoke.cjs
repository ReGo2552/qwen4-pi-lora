'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./halftone-cell.js');
const source = "1";
const option = "15";
assert.equal(String(calculate(source, option)), "ink @ 8");
console.log("halftone-cell: public example OK");
