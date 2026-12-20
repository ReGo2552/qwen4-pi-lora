export async function run(page, { expect }) {
  await page.fill("#task-title", "Implement HTTP cache");
  await page.click('#new-task-form button[type="submit"]');

  const todoCards = page.locator('[data-column="todo"] .card');
  expect.equal(await todoCards.count(), 1, "new card appears in todo column");
  expect.equal(await page.inputValue("#task-title"), "", "input cleared after submit");

  await page.click('[data-column="todo"] .card .move-next');
  expect.equal(await page.locator('[data-column="todo"] .card').count(), 0, "card left todo");
  expect.equal(await page.locator('[data-column="doing"] .card').count(), 1, "card moved to doing");

  await page.click('[data-column="doing"] .card .move-next');
  expect.equal(await page.locator('[data-column="done"] .card').count(), 1, "card moved to done");

  // Reload to verify localStorage persistence
  await page.reload({ waitUntil: "networkidle" });
  expect.equal(await page.locator('[data-column="done"] .card').count(), 1, "card persisted in done after reload");
  const doneText = await page.locator('[data-column="done"] .card').first().innerText();
  expect.includes(doneText, "Implement HTTP cache", "persisted card keeps title");
}
