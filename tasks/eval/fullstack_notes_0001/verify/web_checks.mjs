export async function run(page, { expect }) {
  await page.fill("#note-title", "Release checklist");
  await page.fill("#note-body", "Run go test -race before deploy");
  await page.click('#note-form button[type="submit"]');

  const items = page.locator("#notes-list .note-item");
  await items.first().waitFor({ state: "visible" });
  expect.equal(await items.count(), 1, "created note rendered in #notes-list");
  expect.includes(await items.first().innerText(), "Release checklist", "note displays title");

  // Reload to confirm persistence in Go backend
  await page.reload({ waitUntil: "networkidle" });
  expect.equal(await page.locator("#notes-list .note-item").count(), 1, "note persisted via backend");

  // Delete via UI button
  await page.click("#notes-list .note-item .delete-note");
  await page.waitForFunction(() => document.querySelectorAll("#notes-list .note-item").length === 0);
  await page.reload({ waitUntil: "networkidle" });
  expect.equal(await page.locator("#notes-list .note-item").count(), 0, "note stays deleted after reload");
}
