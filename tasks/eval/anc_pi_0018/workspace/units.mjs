// canonical absolute = reading * scale + offset; deltas only use scale.
export const units={
  "m": {
    "label": "metre",
    "dimension": "length",
    "scale": 1,
    "offset": 0
  },
  "km": {
    "label": "kilometre",
    "dimension": "length",
    "scale": 1000,
    "offset": 0
  },
  "dm": {
    "label": "decimetre",
    "dimension": "length",
    "scale": 0.1,
    "offset": 0
  },
  "cm": {
    "label": "centimetre",
    "dimension": "length",
    "scale": 0.01,
    "offset": 0
  },
  "mm": {
    "label": "millimetre",
    "dimension": "length",
    "scale": 0.001,
    "offset": 0
  },
  "um": {
    "label": "micrometre",
    "dimension": "length",
    "scale": 1e-06,
    "offset": 0
  },
  "nm": {
    "label": "nanometre",
    "dimension": "length",
    "scale": 1e-09,
    "offset": 0
  },
  "in": {
    "label": "inch",
    "dimension": "length",
    "scale": 0.0254,
    "offset": 0
  },
  "ft": {
    "label": "foot",
    "dimension": "length",
    "scale": 0.3048,
    "offset": 0
  },
  "yd": {
    "label": "yard",
    "dimension": "length",
    "scale": 0.9144,
    "offset": 0
  },
  "mi": {
    "label": "mile",
    "dimension": "length",
    "scale": 1609.344,
    "offset": 0
  },
  "nmi": {
    "label": "nautical mile",
    "dimension": "length",
    "scale": 1852,
    "offset": 0
  },
  "m2": {
    "label": "square metre",
    "dimension": "area",
    "scale": 1,
    "offset": 0
  },
  "cm2": {
    "label": "square centimetre",
    "dimension": "area",
    "scale": 0.0001,
    "offset": 0
  },
  "mm2": {
    "label": "square millimetre",
    "dimension": "area",
    "scale": 1e-06,
    "offset": 0
  },
  "km2": {
    "label": "square kilometre",
    "dimension": "area",
    "scale": 1000000.0,
    "offset": 0
  },
  "ha": {
    "label": "hectare",
    "dimension": "area",
    "scale": 10000,
    "offset": 0
  },
  "acre": {
    "label": "acre",
    "dimension": "area",
    "scale": 4046.8564224,
    "offset": 0
  },
  "ft2": {
    "label": "square foot",
    "dimension": "area",
    "scale": 0.09290304,
    "offset": 0
  },
  "in2": {
    "label": "square inch",
    "dimension": "area",
    "scale": 0.00064516,
    "offset": 0
  },
  "kg": {
    "label": "kilogram",
    "dimension": "mass",
    "scale": 1,
    "offset": 0
  },
  "g": {
    "label": "gram",
    "dimension": "mass",
    "scale": 0.001,
    "offset": 0
  },
  "mg": {
    "label": "milligram",
    "dimension": "mass",
    "scale": 1e-06,
    "offset": 0
  },
  "ug": {
    "label": "microgram",
    "dimension": "mass",
    "scale": 1e-09,
    "offset": 0
  },
  "t": {
    "label": "tonne",
    "dimension": "mass",
    "scale": 1000,
    "offset": 0
  },
  "grain": {
    "label": "grain",
    "dimension": "mass",
    "scale": 6.479891e-05,
    "offset": 0
  },
  "lb": {
    "label": "pound",
    "dimension": "mass",
    "scale": 0.45359237,
    "offset": 0
  },
  "oz": {
    "label": "ounce",
    "dimension": "mass",
    "scale": 0.028349523125,
    "offset": 0
  },
  "st": {
    "label": "stone",
    "dimension": "mass",
    "scale": 6.35029318,
    "offset": 0
  },
  "s": {
    "label": "second",
    "dimension": "duration",
    "scale": 1,
    "offset": 0
  },
  "ms": {
    "label": "millisecond",
    "dimension": "duration",
    "scale": 0.001,
    "offset": 0
  },
  "us": {
    "label": "microsecond",
    "dimension": "duration",
    "scale": 1e-06,
    "offset": 0
  },
  "ns": {
    "label": "nanosecond",
    "dimension": "duration",
    "scale": 1e-09,
    "offset": 0
  },
  "min": {
    "label": "minute",
    "dimension": "duration",
    "scale": 60,
    "offset": 0
  },
  "h": {
    "label": "hour",
    "dimension": "duration",
    "scale": 3600,
    "offset": 0
  },
  "day": {
    "label": "day",
    "dimension": "duration",
    "scale": 86400,
    "offset": 0
  },
  "week": {
    "label": "week",
    "dimension": "duration",
    "scale": 604800,
    "offset": 0
  },
  "L": {
    "label": "litre",
    "dimension": "volume",
    "scale": 1,
    "offset": 0
  },
  "mL": {
    "label": "millilitre",
    "dimension": "volume",
    "scale": 0.001,
    "offset": 0
  },
  "cL": {
    "label": "centilitre",
    "dimension": "volume",
    "scale": 0.01,
    "offset": 0
  },
  "dL": {
    "label": "decilitre",
    "dimension": "volume",
    "scale": 0.1,
    "offset": 0
  },
  "m3": {
    "label": "cubic metre",
    "dimension": "volume",
    "scale": 1000,
    "offset": 0
  },
  "cm3": {
    "label": "cubic centimetre",
    "dimension": "volume",
    "scale": 0.001,
    "offset": 0
  },
  "in3": {
    "label": "cubic inch",
    "dimension": "volume",
    "scale": 0.016387064,
    "offset": 0
  },
  "ft3": {
    "label": "cubic foot",
    "dimension": "volume",
    "scale": 28.316846592,
    "offset": 0
  },
  "m/s": {
    "label": "metres per second",
    "dimension": "speed",
    "scale": 1,
    "offset": 0
  },
  "km/h": {
    "label": "kilometres per hour",
    "dimension": "speed",
    "scale": 0.2777777777777778,
    "offset": 0
  },
  "mi/h": {
    "label": "miles per hour",
    "dimension": "speed",
    "scale": 0.44704,
    "offset": 0
  },
  "ft/s": {
    "label": "feet per second",
    "dimension": "speed",
    "scale": 0.3048,
    "offset": 0
  },
  "kn": {
    "label": "knot",
    "dimension": "speed",
    "scale": 0.5144444444444445,
    "offset": 0
  },
  "B": {
    "label": "byte",
    "dimension": "data",
    "scale": 1,
    "offset": 0
  },
  "bit": {
    "label": "bit",
    "dimension": "data",
    "scale": 0.125,
    "offset": 0
  },
  "kB": {
    "label": "kilobyte",
    "dimension": "data",
    "scale": 1000,
    "offset": 0
  },
  "MB": {
    "label": "megabyte",
    "dimension": "data",
    "scale": 1000000.0,
    "offset": 0
  },
  "GB": {
    "label": "gigabyte",
    "dimension": "data",
    "scale": 1000000000.0,
    "offset": 0
  },
  "KiB": {
    "label": "kibibyte",
    "dimension": "data",
    "scale": 1024,
    "offset": 0
  },
  "MiB": {
    "label": "mebibyte",
    "dimension": "data",
    "scale": 1048576,
    "offset": 0
  },
  "GiB": {
    "label": "gibibyte",
    "dimension": "data",
    "scale": 1073741824,
    "offset": 0
  },
  "K": {
    "label": "kelvin",
    "dimension": "temperature",
    "scale": 1,
    "offset": 0
  },
  "degC": {
    "label": "degree Celsius",
    "dimension": "temperature",
    "scale": 1,
    "offset": 273.15
  },
  "degF": {
    "label": "degree Fahrenheit",
    "dimension": "temperature",
    "scale": 0.5555555555555556,
    "offset": 255.3722222222222
  },
  "degR": {
    "label": "degree Rankine",
    "dimension": "temperature",
    "scale": 0.5555555555555556,
    "offset": 0
  }
};
export function convert(value,from,to,kind="absolute"){
 const source=units[from], dest=units[to];
 if(!source || !dest || !Number.isFinite(value) || source.dimension!==dest.dimension)return null;
 const canonical=(value + source.offset) * source.scale;
 return canonical / dest.scale - dest.offset;
}
