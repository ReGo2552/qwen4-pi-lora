'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./jigsaw-edges.js');
const source = "00";
const option = "00";
assert.equal(String(calculate(source, option)), "fit");
console.log("jigsaw-edges: public example OK");
