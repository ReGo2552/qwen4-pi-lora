export const sheetName = "Отчёт формы выбора";
export const labels = [
  "Элементы group:код option:значение disabled:значение",
  "Выбранные значения и отключённые группы через /"
];
export const specimens = [
  {
    "label": "Образец 1",
    "a": "option:a group:red option:b option:b group:blue option:c",
    "b": "c b a / blue"
  },
  {
    "label": "Образец 2",
    "a": "disabled:a option:b",
    "b": "a /"
  }
];
