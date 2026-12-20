'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./corner-tiles.js');
const source = [];
const option = "convex";
assert.equal(String(calculate(source, option)), "0");
console.log("corner-tiles: public example OK");
