export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  let pin = null;
  const memory = part.querySelector('[data-memory]');
  const swap = action('swap');
  function refresh() {
    memory.value = pin ? pin.answer : '';
    swap.disabled = !pin;
  }
  action('pin').onclick = () => {
    pin = work.snapshot();
    refresh();
  };
  swap.onclick = () => {
    if (!pin) return;
    const previous = work.snapshot();
    work.restore(pin);
    pin = pin;
    refresh();
  };
  refresh();
  part.dataset.ready='yes';
}
