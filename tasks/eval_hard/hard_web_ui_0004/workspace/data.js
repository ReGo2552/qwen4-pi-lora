export const seed = {
  limit: 9,
  units: [
    ['base', 1, []],
    ['lens', 2, ['base']],
    ['ink', 2, ['base']],
    ['print', 2, ['lens', 'ink']],
    ['frame', 3, ['lens']],
    ['show', 3, ['print', 'frame']]
  ]
};
