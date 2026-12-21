// The check of the extension in a real browser: npm run check:browser.
// It loads the built extension in Chromium, saves the settings, opens a
// ticket of the stand-in of Jira, presses the button and follows the run to
// its merge request. It fails when a step does not show. The screenshots go
// to check/out/. It calls no real Jira, no real GitLab and no model.
import assert from "node:assert/strict";
import { cp, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright-core";
import { start } from "./standin.mjs";

const here = fileURLToPath(new URL(".", import.meta.url));
const out = `${here}out`;
const loaded = `${out}/extension`;

await rm(out, { recursive: true, force: true });
await mkdir(out, { recursive: true });
await cp(`${here}../dist`, loaded, { recursive: true });
// Nobody is there to answer the question of the browser, so this copy has
// the local machine as a host from the start. The real manifest names none.
const manifest = JSON.parse(await readFile(`${loaded}/manifest.json`, "utf8"));
manifest.host_permissions = ["http://localhost/*", "http://127.0.0.1/*"];
await writeFile(`${loaded}/manifest.json`, JSON.stringify(manifest, null, 2));

const sites = await start();
const context = await chromium.launchPersistentContext(`${out}/profile`, {
  channel: "chromium",
  headless: !process.argv.includes("--headed"),
  viewport: { width: 1360, height: 860 },
  args: [`--disable-extensions-except=${loaded}`, `--load-extension=${loaded}`],
});
const steps = [];
const step = (text) => {
  steps.push(text);
  console.log(`ok  ${text}`);
};
const shot = async (page, name) => {
  // A part that moves in is shown when it has arrived.
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${out}/${name}.png` });
};

try {
  const worker = context.serviceWorkers()[0] ?? (await context.waitForEvent("serviceworker"));
  const id = new URL(worker.url()).host;

  // The person is signed in to both sites in this browser.
  const page = context.pages()[0] ?? (await context.newPage());
  await page.goto(`${sites.gitlab}/users/sign_in?auto=1`);
  await page.goto(`${sites.jira}/login.jsp`);

  // 1. The settings.
  const options = await context.newPage();
  await options.goto(`chrome-extension://${id}/options.html`);
  await options.fill("#jiraUrl", sites.jira);
  await options.fill("#gitlabUrl", `${sites.gitlab}/`);
  await options.fill("#project", "shop/orders");
  await options.click('[data-test="gitlab"]');
  await options.locator('[data-result="gitlab"]', { hasText: "Signed in to GitLab as ana." }).waitFor();
  await options.click('[data-test="jira"]');
  await options.locator('[data-result="jira"]', { hasText: "Signed in to Jira as Ana Kovac." }).waitFor();
  step("the settings page says who is signed in to GitLab and to Jira");
  await options.click(".save");
  await options.locator(".status.ok", { hasText: "Saved." }).waitFor();
  await shot(options, "1-settings");
  step("the settings are saved");
  await options.close();

  // 2. The ticket: the panel with the big button. Nothing is started yet.
  await page.goto(`${sites.jira}/browse/SHOP-12`);
  const panel = page.locator("#baukasten-factory-panel");
  await panel.locator(".go", { hasText: "Start implementation" }).waitFor();
  assert.equal(await panel.locator(".target").textContent(), "shop/orders · default branch");
  assert.equal(sites.state.pipelines.length, 0, "opening a ticket must start nothing (BR-0803)");
  await shot(page, "2-ticket");
  step("a ticket shows the panel with the button Start implementation, and starts nothing");

  // 3. The click starts a pipeline with the session of the browser.
  await panel.locator(".go").click();
  await panel.locator(".graph .phase").first().waitFor();
  assert.equal(sites.state.pipelines.length, 1);
  const carried = sites.state.started[0];
  assert.equal(carried.origin, sites.gitlab, "the start must carry the origin of GitLab");
  assert.equal(carried.site, "none", "the browser marks the request as sent by no site");
  assert.equal(carried.body.ref, "main");
  assert.equal(carried.body.variables[0].key, "FACTORY_INTENT");
  assert.equal(carried.body.variables[0].value.split("\n")[0], "# SHOP-12: Customers can cancel an order");
  assert.match(carried.body.variables[0].value, /Ticket: http:\/\/localhost:\d+\/browse\/SHOP-12/);
  step("the click starts one pipeline, with the token of a GitLab page, the origin of GitLab and the ticket as the request");

  await page.locator('[data-comment="10041"]', { hasText: "the implementation is at work" }).waitFor();
  assert.equal(sites.state.comments.length, 1);
  await shot(page, "3-started");
  step("the ticket has one comment that says the implementation is at work");

  // 4. The run moves on, and the graph and the comment follow.
  const stage = async (n, text, name) => {
    sites.state.stage = n;
    await panel.locator(".card", { hasText: text }).waitFor({ timeout: 20000 });
    await shot(page, name);
  };
  await stage(1, "The factory works at the step specify.", "4-specify");
  await stage(3, "The factory works at the step verify, task 1 of 2.", "5-inner-loop");
  assert.deepEqual(await panel.locator(".card .step .chip-name").evaluateAll((nodes) => nodes.map((n) => n.textContent)), [
    "specify",
    "plan",
    "scenarios",
    "implement",
    "verify · attempt 2 of 3",
  ]);
  assert.equal(await panel.locator(".card .loop-name").textContent(), "inner · task 1 of 2");
  step("the graph shows the steps of the factory from the log of the job, with the task and the attempt at work");

  // The overlay over the ticket, and back.
  await panel.locator('[data-id="overlay"]').click();
  await panel.locator('[role="dialog"] .graph').waitFor();
  await shot(page, "6-overlay");
  await page.keyboard.press("Escape");
  await panel.locator('[role="dialog"]').waitFor({ state: "detached" });
  step("the graph opens as an overlay over the ticket, and the escape key closes it");

  await stage(4, "has not started", "7-produced");
  await stage(5, "The gates run again on a clean machine.", "8-gates");
  await stage(sites.lastStage, "The merge request !8 is ready for review.", "9-merge-request");
  assert.equal(await panel.locator(".badge").textContent(), "Ready for review");
  assert.equal(await panel.locator(".out.main").getAttribute("href"), `${sites.gitlab}/shop/orders/-/merge_requests/8`);
  assert.equal(await panel.locator(".again").textContent(), "Start again");
  step("the run ends with a link to the merge request");

  await page.locator('[data-comment="10041"]', { hasText: "the implementation is ready for review" }).waitFor();
  assert.equal(sites.state.comments.length, 1, "a run has one comment (BR-0805)");
  assert.ok(sites.state.commentWrites.length > 2, "the comment is written again when the state changes");
  assert.ok(sites.state.commentWrites.slice(1).every((write) => write.startsWith("PUT ")), "the comment is written again in place");
  await page.evaluate(() => document.querySelector("#comments").scrollIntoView());
  await shot(page, "10-comment");
  step(`the one comment of the run was written ${sites.state.commentWrites.length} times in place and holds the result`);

  // 5. The state is kept: a new load of the ticket shows the run, and the panel folds.
  await page.reload();
  await panel.locator(".badge", { hasText: "Ready for review" }).waitFor();
  await panel.locator('[data-id="fold"]').click();
  await panel.locator(".pill", { hasText: "SHOP-12" }).waitFor();
  await shot(page, "11-folded");
  step("a new load of the ticket shows the run again, and the panel folds to a mark");

  // 6. A ticket of another key has no run.
  await page.goto(`${sites.jira}/browse/SHOP-13`);
  await panel.locator(".pill").click();
  await panel.locator(".go", { hasText: "Start implementation" }).waitFor();
  step("another ticket has no run and shows the button");

  assert.deepEqual(sites.state.refused, [], "no request of the extension was refused by a stand-in");
  console.log(`\nextension: ${steps.length} steps passed in Chromium ${context.browser()?.version() ?? ""}. Screenshots: ${out}`);
} catch (thrown) {
  for (const [i, open] of context.pages().entries()) {
    await open.screenshot({ path: `${out}/failed-${i}.png` }).catch(() => {});
  }
  console.error(`\nfailed after: ${steps.at(-1) ?? "the start"}`);
  console.error("refused by a stand-in:", sites.state.refused);
  throw thrown;
} finally {
  await context.close();
  await sites.close();
}
