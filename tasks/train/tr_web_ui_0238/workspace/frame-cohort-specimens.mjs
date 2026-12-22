export const sheetName = "Animation frame turn wheel";
export const labels = [
  "Initial callback names",
  "Commands tick cancel:name or when:name>new"
];
export const specimens = [
  {
    "label": "Specimen 1",
    "a": "a a",
    "b": "when:a>b when:a>c tick cancel:c tick tick"
  },
  {
    "label": "Specimen 2",
    "a": "seed",
    "b": "when:seed>x when:seed>y tick tick"
  }
];
