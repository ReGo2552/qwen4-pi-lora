export const sheetName = "Стек трансформаций Canvas";
export const labels = [
  "Начальная точка x y",
  "save restore t:dx,dy s:sx,sy mark"
];
export const specimens = [
  {
    "label": "Образец 1",
    "a": "1 2",
    "b": "s:2,3 save t:-1,2 mark restore mark"
  },
  {
    "label": "Образец 2",
    "a": "0 0",
    "b": "restore t:4,-1 mark"
  }
];
