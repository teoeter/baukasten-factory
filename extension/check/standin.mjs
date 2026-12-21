// Stand-ins of Jira and of GitLab for the check in a browser
// (check/browser.mjs). They answer on the local machine what the extension
// asks, and they are as strict as the real ones are said to be: GitLab
// starts a pipeline only with the session cookie, the token of its page and
// its own Origin, and Jira takes a comment only with its session cookie and
// its own Origin (ADR-0056). A run moves on when the check says so. Nothing
// here calls a real site or a model.
import http from "node:http";

const token = "standin-csrf-token";
const runId = "20261221-101500-a1b2";

/** The log of the job factory-produce, as far as each stage of the run. */
const lines = [
  [],
  [`run ${runId}`, "step outer/specify: agent started, attempt 1 of 3"],
  [
    "step outer/specify: agent finished: 14 turn(s), $0.31, 48s",
    "gate outer/specify: PASS",
    "  pass    spec-as-code/spec-structure (validator, block)",
    "step outer/plan: agent started, attempt 1 of 3",
    "step outer/plan: agent finished: 9 turn(s), $0.22, 31s",
    "gate outer/plan: PASS",
    "  pass    go-tdd/plan-structure (validator, block)",
    "step outer/scenarios: no guidance installed, no agent started",
    "gate outer/scenarios: PASS",
    "  no checks attached",
    "task T1 (1 of 2): started: Cancel an order that is not dispatched",
    "step inner/implement: agent started, attempt 1 of 3",
  ],
  [
    "step inner/implement: agent finished: 22 turn(s), $0.64, 2m3s",
    "gate inner/implement: PASS",
    "  no checks attached",
    "step inner/verify: agent started, attempt 1 of 3",
    "step inner/verify: agent finished: 6 turn(s), $0.12, 20s",
    "gate inner/verify: FAIL",
    "  fail    go-tdd/go-test (validator, block)",
    "          app/orders/cancel_test.go:41 [go-test] TestCancelDispatchedOrder failed",
    "step inner/verify: agent started, attempt 2 of 3",
  ],
  [
    "step inner/verify: agent finished: 8 turn(s), $0.15, 26s",
    "gate inner/verify: PASS",
    "  pass    go-tdd/go-test (validator, block)",
    "step inner/refine: agent started, attempt 1 of 3",
    "step inner/refine: agent finished: 5 turn(s), $0.09, 17s",
    "gate inner/refine: PASS",
    "  no checks attached",
    "task T1 (1 of 2): passed",
    "task T2 (2 of 2): started: Refuse to cancel a dispatched order",
    "step inner/implement: agent started, attempt 1 of 3",
    "step inner/implement: agent finished: 12 turn(s), $0.30, 58s",
    "gate inner/implement: PASS",
    "  no checks attached",
    "step inner/verify: agent started, attempt 1 of 3",
    "step inner/verify: agent finished: 4 turn(s), $0.08, 12s",
    "gate inner/verify: PASS",
    "  pass    go-tdd/go-test (validator, block)",
    "step inner/refine: agent started, attempt 1 of 3",
    "step inner/refine: agent finished: 3 turn(s), $0.05, 9s",
    "gate inner/refine: PASS",
    "  no checks attached",
    "task T2 (2 of 2): passed",
    "gate outer/build: PASS",
    "  pass    go-tdd/go-build (validator, block)",
    "step outer/review: agent started, attempt 1 of 3",
    "step outer/review: agent finished: 7 turn(s), $0.18, 35s",
    "gate outer/review: PASS",
    "  pass    code-review/code-quality (judge, block) score 0.86",
    "step outer/release: no guidance installed, no agent started",
    "step outer/release: action git-release/commit-change done",
    "gate outer/release: PASS",
    "  no checks attached",
  ],
];

/** What GitLab shows at each stage: the job that produces, then the pipeline of the branch. */
const stages = [
  { produce: "pending" },
  { produce: "running" },
  { produce: "running" },
  { produce: "running" },
  { produce: "success" },
  { produce: "success", gates: "running", mergeRequest: "created" },
  { produce: "success", gates: "success", mergeRequest: "success", open: true },
];

const ticketPage = (key) => `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>[${key}] Customers can cancel an order</title>
<meta name="ajs-issue-key" content="${key}">
<style>
  body { margin: 0; font: 14px/1.5 -apple-system, "Segoe UI", sans-serif; color: #172b4d; background: #fff; }
  nav { height: 48px; background: #f4f5f7; border-bottom: 1px solid #dfe1e6; display: flex; align-items: center; gap: 20px; padding: 0 24px; color: #42526e; font-weight: 600; }
  main { max-width: 860px; padding: 28px 40px 240px; }
  .crumbs { color: #6b778c; font-size: 13px; } h1 { font-size: 24px; font-weight: 500; margin: 6px 0 18px; }
  dl { display: grid; grid-template-columns: 110px 1fr 110px 1fr; gap: 6px 12px; margin: 0 0 22px; color: #42526e; } dt { color: #6b778c; } dd { margin: 0; }
  h2 { font-size: 14px; margin: 22px 0 8px; } .comment { border-top: 1px solid #dfe1e6; padding: 12px 0; }
  .comment .who { font-weight: 600; margin-bottom: 4px; } .comment h4 { margin: 4px 0; font-size: 14px; }
  table { border-collapse: collapse; margin: 8px 0; } td, th { border: 1px solid #c1c7d0; padding: 4px 10px; text-align: left; } th { background: #f4f5f7; }
  code { background: #f4f5f7; padding: 1px 4px; border-radius: 3px; }
</style></head>
<body><nav><span>Ticket system (stand-in)</span><span>Dashboards</span><span>Projects</span><span>Issues</span><span>Boards</span></nav>
<main>
  <div class="crumbs">Shop / ${key}</div>
  <h1>Customers can cancel an order</h1>
  <dl><dt>Type</dt><dd>Story</dd><dt>Status</dt><dd>To Do</dd><dt>Priority</dt><dd>High</dd><dt>Labels</dt><dd>orders, checkout</dd></dl>
  <h2>Description</h2>
  <p>As a customer I want to cancel an order that is not dispatched yet, so that I do not have to send it back.</p>
  <ul><li>An order that is dispatched cannot be cancelled.</li><li>A cancelled order is refunded in full.</li></ul>
  <h2>Comments</h2><div id="comments"></div>
</main>
<script>
  // Shows the comments of the ticket, with a little of the wiki markup.
  const icons = { "(/)": "✅", "(x)": "❌", "(on)": "🟢", "(off)": "⚪", "(-)": "➖" };
  const inline = (text) => text
    .replace(/&/g, "&amp;").replace(/</g, "&lt;")
    .replace(/\\(\\/\\)|\\(x\\)|\\(on\\)|\\(off\\)|\\(-\\)/g, (m) => icons[m])
    .replace(/\\[([^|\\]]+)\\|([^\\]]+)\\]/g, '<a href="$2">$1</a>')
    .replace(/\\{\\{([^}]+)\\}\\}/g, "<code>$1</code>")
    .replace(/(^|\\s)\\*([^*]+)\\*/g, "$1<b>$2</b>").replace(/^_(.+)_$/, "<i>$1</i>")
    .replace(/\\\\(.)/g, "$1");
  function render(body) {
    let html = "", table = false;
    for (const line of body.split("\\n")) {
      const row = line.startsWith("||") ? "th" : line.startsWith("|") ? "td" : "";
      if (row && !table) { html += "<table>"; table = true; }
      if (!row && table) { html += "</table>"; table = false; }
      if (row) {
        const cells = line.split(row === "th" ? "||" : /(?<!\\[[^\\]]*)\\|/).slice(1, -1);
        html += "<tr>" + cells.map((c) => "<" + row + ">" + inline(c) + "</" + row + ">").join("") + "</tr>";
      } else if (line.startsWith("h4. ")) html += "<h4>" + inline(line.slice(4)) + "</h4>";
      else if (line.trim() !== "") html += "<p>" + inline(line) + "</p>";
    }
    return html + (table ? "</table>" : "");
  }
  async function show() {
    const res = await fetch("/rest/api/2/issue/${key}/comment");
    const { comments } = await res.json();
    document.getElementById("comments").innerHTML = comments.length === 0 ? "<p>There are no comments yet on this issue.</p>"
      : comments.map((c) => '<div class="comment" data-comment="' + c.id + '"><div class="who">Ana Kovac</div>' + render(c.body) + "</div>").join("");
  }
  show(); setInterval(show, 1000);
</script></body></html>`;

function listen(handler) {
  const server = http.createServer(async (req, res) => {
    let body = "";
    for await (const chunk of req) {
      body += chunk;
    }
    try {
      await handler(req, res, body);
    } catch (thrown) {
      res.writeHead(500).end(String(thrown));
    }
  });
  return new Promise((resolve) => server.listen(0, () => resolve(server)));
}

const json = (res, status, body) => res.writeHead(status, { "Content-Type": "application/json" }).end(JSON.stringify(body));
const cookieOf = (req, name) => (req.headers.cookie ?? "").split(/;\s*/).some((part) => part.startsWith(`${name}=`));

/** Starts both stand-ins. state is what the check reads and sets. */
export async function start() {
  const state = {
    /** The stage of the run: an index of stages. The check moves it on. */
    stage: 0,
    pipelines: [],
    /** What the request that started a pipeline carried. */
    started: [],
    comments: [],
    commentWrites: [],
    refused: [],
  };

  const jiraServer = await listen((req, res, body) => {
    const url = new URL(req.url, "http://localhost");
    const signedIn = cookieOf(req, "JSESSIONID");
    if (url.pathname === "/login.jsp") {
      res.writeHead(200, { "Set-Cookie": "JSESSIONID=standin; Path=/; HttpOnly; SameSite=Lax", "Content-Type": "text/html" }).end("Signed in to the ticket system.");
      return;
    }
    const browse = /^\/browse\/([A-Z]+-\d+)$/.exec(url.pathname);
    if (browse) {
      res.writeHead(200, { "Content-Type": "text/html" }).end(ticketPage(browse[1]));
      return;
    }
    if (!signedIn) {
      json(res, 401, { errorMessages: ["You are not authenticated."] });
      return;
    }
    if (url.pathname === "/rest/api/2/myself") {
      json(res, 200, { name: "ana", displayName: "Ana Kovac" });
      return;
    }
    const comment = /^\/rest\/api\/2\/issue\/([A-Z]+-\d+)\/comment(?:\/(\d+))?$/.exec(url.pathname);
    if (comment && req.method === "GET") {
      json(res, 200, { comments: state.comments.filter((c) => c.key === comment[1]) });
      return;
    }
    if (comment) {
      // Jira refuses a request of a browser that names another origin, or lacks its header.
      if (req.headers.origin !== jira || req.headers["x-atlassian-token"] !== "no-check") {
        state.refused.push(`jira ${req.method} origin=${req.headers.origin}`);
        res.writeHead(403).end("XSRF check failed");
        return;
      }
      const text = JSON.parse(body).body;
      state.commentWrites.push(`${req.method} ${url.pathname}`);
      if (req.method === "POST") {
        const made = { id: String(10041 + state.comments.length), key: comment[1], body: text };
        state.comments.push(made);
        json(res, 201, made);
        return;
      }
      const found = state.comments.find((c) => c.id === comment[2]);
      if (!found) {
        json(res, 404, {});
        return;
      }
      found.body = text;
      json(res, 200, found);
      return;
    }
    const issue = /^\/rest\/api\/2\/issue\/([A-Z]+-\d+)$/.exec(url.pathname);
    if (issue) {
      json(res, 200, {
        key: issue[1],
        fields: {
          summary: "Customers can cancel an order",
          description:
            "As a customer I want to cancel an order that is not dispatched yet, so that I do not have to send it back.\r\n\r\n* An order that is dispatched cannot be cancelled.\r\n* A cancelled order is refunded in full.",
          issuetype: { name: "Story" },
          priority: { name: "High" },
          labels: ["orders", "checkout"],
        },
      });
      return;
    }
    json(res, 404, {});
  });
  const jira = `http://localhost:${jiraServer.address().port}`;

  const gitlabServer = await listen((req, res, body) => {
    const url = new URL(req.url, "http://127.0.0.1");
    const path = url.pathname;
    const signedIn = cookieOf(req, "_gitlab_session");
    const stage = stages[state.stage];
    const page = (id) => `${gitlab}/shop/orders/-/${id}`;
    if (path === "/users/sign_in") {
      const headers = { "Content-Type": "text/html" };
      if (url.searchParams.has("auto")) {
        headers["Set-Cookie"] = "_gitlab_session=standin; Path=/; HttpOnly; SameSite=Lax";
      }
      res.writeHead(200, headers).end("<html><body>Sign in to GitLab (stand-in)</body></html>");
      return;
    }
    if (path === "/shop/orders/-/pipelines/new") {
      if (!signedIn) {
        res.writeHead(302, { Location: "/users/sign_in" }).end();
        return;
      }
      res.writeHead(200, { "Content-Type": "text/html" }).end(`<html><head><meta name="csrf-token" content="${token}" /></head><body>Run pipeline</body></html>`);
      return;
    }
    if (path.startsWith("/shop/orders/-/")) {
      res.writeHead(200, { "Content-Type": "text/html" }).end(`<html><body>GitLab (stand-in): ${path}</body></html>`);
      return;
    }
    if (!path.startsWith("/api/v4/")) {
      res.writeHead(404).end();
      return;
    }
    if (!signedIn) {
      json(res, 401, { message: "401 Unauthorized" });
      return;
    }
    if (path === "/api/v4/user") {
      json(res, 200, { username: "ana", name: "Ana Kovac" });
    } else if (path === "/api/v4/projects/shop%2Forders") {
      json(res, 200, { id: 7, path_with_namespace: "shop/orders", default_branch: "main", web_url: `${gitlab}/shop/orders` });
    } else if (path === "/api/v4/projects/7/pipeline" && req.method === "POST") {
      const carried = { token: req.headers["x-csrf-token"], origin: req.headers.origin, site: req.headers["sec-fetch-site"], body: JSON.parse(body) };
      // As GitLab: a request that changes something with the session needs the token and its own origin.
      if (carried.token !== token || carried.origin !== gitlab) {
        state.refused.push(`gitlab POST token=${carried.token} origin=${carried.origin}`);
        json(res, 401, { message: "401 Unauthorized" });
        return;
      }
      state.started.push(carried);
      state.pipelines.push(41 + state.pipelines.length);
      state.stage = 0;
      json(res, 201, { id: state.pipelines.at(-1), status: "created", web_url: page(`pipelines/${state.pipelines.at(-1)}`) });
    } else if (/^\/api\/v4\/projects\/7\/pipelines\/\d+\/jobs$/.test(path)) {
      const id = Number(path.split("/")[6]);
      if (id >= 900) {
        json(res, 200, [
          { id: 902, name: "factory-gates", status: stage.gates, web_url: page("jobs/902") },
          { id: 903, name: "factory-merge-request", status: stage.mergeRequest, web_url: page("jobs/903") },
        ]);
      } else {
        json(res, 200, [{ id: 901, name: "factory-produce", status: stage.produce, web_url: page("jobs/901") }]);
      }
    } else if (/^\/api\/v4\/projects\/7\/pipelines\/\d+$/.test(path)) {
      const id = Number(path.split("/").pop());
      json(res, 200, { id, status: "running", web_url: page(`pipelines/${id}`) });
    } else if (path === "/api/v4/projects/7/jobs/901/trace") {
      // What a job log of GitLab looks like: the mark of a section, a colour, then the lines.
      const head = `section_start:1766311200:step_script\r\u001b[0K\u001b[32;1m$ factory produce --progress plain --intent "$FACTORY_INTENT"\u001b[0;m\n`;
      res.writeHead(200, { "Content-Type": "text/plain" }).end(head + lines.slice(0, Math.min(state.stage, lines.length - 1) + 1).flat().join("\n") + "\n");
    } else if (path === "/api/v4/projects/7/pipelines") {
      const known = url.searchParams.get("ref") === `factory/${runId}` && stage.gates;
      json(res, 200, known ? [{ id: 900 + state.pipelines.length, status: "running", web_url: page("pipelines/900") }] : []);
    } else if (path === "/api/v4/projects/7/merge_requests") {
      json(res, 200, stage.open ? [{ iid: 8, title: "SHOP-12: Customers can cancel an order", state: "opened", web_url: page("merge_requests/8") }] : []);
    } else {
      json(res, 404, { message: "404 Not found" });
    }
  });
  const gitlab = `http://127.0.0.1:${gitlabServer.address().port}`;

  return {
    jira,
    gitlab,
    state,
    lastStage: stages.length - 1,
    close: () => Promise.all([jiraServer, gitlabServer].map((server) => new Promise((done) => server.close(done)))),
  };
}

// Run alone, the stand-ins stay up, to look at the extension by hand:
// node check/standin.mjs, then set the two addresses in the settings.
if (import.meta.url === `file://${process.argv[1]}`) {
  const up = await start();
  console.log(`Jira (stand-in):   ${up.jira}/browse/SHOP-12   sign in: ${up.jira}/login.jsp`);
  console.log(`GitLab (stand-in): ${up.gitlab}   sign in: ${up.gitlab}/users/sign_in?auto=1`);
  console.log("The run moves on one stage every 8 seconds after it started.");
  setInterval(() => {
    if (up.state.pipelines.length > 0 && up.state.stage < up.lastStage) {
      up.state.stage++;
    }
  }, 8000);
}
