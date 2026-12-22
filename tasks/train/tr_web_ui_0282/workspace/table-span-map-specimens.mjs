export const sheetName = "Table occupancy reader";
export const labels = [
  "Rows of id:rowspan:colspan, slash separates rows",
  "Requested row:column"
];
export const specimens = [
  {
    "label": "Specimen 1",
    "a": "A:0:1 B:1:2 / C:1:2 / D:1:1",
    "b": "0:2 1:0 1:2 2:0 2:1"
  },
  {
    "label": "Specimen 2",
    "a": "X:2:2 / Y:1:1",
    "b": "1:1 1:2 2:0"
  }
];
