'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./silhouette-bench.js');
const source = "10";
const option = "20";
assert.equal(String(calculate(source, option)), "8.00 cm");
console.log("silhouette-bench: public example OK");
