const pads = document.querySelectorAll("button[data-pad]");

function show(counts) {
  for (const [id,count] of Object.entries(counts)) {
    const total = document.querySelector('output[data-total="'+id+'"]');
    total.value = String(Math.max(count,Number(total.value)));
  }
}

async function stamp(button) {
  const response = await fetch("/api/stamps/"+button.dataset.pad+"/imprint",{method:"POST"});
  if (response.ok) show(await response.json());
}

for (const button of pads) {
  let held = null;
  button.addEventListener("pointerdown", event => {
    if (event.button !== 0 || !event.isPrimary || held !== null) return;
    button.setPointerCapture(event.pointerId);
    held = event.pointerId;
    stamp(button);
  });
  const cancel = event => {
    if (held === event.pointerId) held = null;
  };
  button.addEventListener("pointercancel",cancel);
  button.addEventListener("lostpointercapture",cancel);
  button.addEventListener("pointerup", event => {
    if (held !== event.pointerId) return;
    held = null;
    const rect = button.getBoundingClientRect();
    if (event.clientX >= rect.left && event.clientX < rect.right &&
        event.clientY >= rect.top && event.clientY < rect.bottom) {
      stamp(button);
    }
  });
  // Browser-generated keyboard activation has zero mouse click count.
  button.addEventListener("click", event => {
    if (event.detail === 0) stamp(button);
  });
}
fetch("/api/stamps").then(response => response.json()).then(show);
