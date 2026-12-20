'use strict';
const role = document.getElementById('purpose');
const field = document.getElementById('alternative');
const image = document.getElementById('figure');
const message = document.getElementById('audit');
function render() {
  const projection = describe(role.value === 'decorative', field.value);
  if (projection.alternative === null) image.removeAttribute('alt');
  else image.setAttribute('alt', projection.alternative);
  field.disabled = projection.locked;
  message.textContent = projection.message;
}
field.addEventListener('input', render);
role.addEventListener('change', () => {
  if (role.value === 'decorative') field.value = '';
  render();
});
document.getElementById('restore').addEventListener('click', () => {
  role.value='informative';
  field.value=field.defaultValue;
  render();
});
render();
