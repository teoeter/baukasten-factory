import { expect, test, vi } from "vitest";
import { Trouble } from "../workflow/model";
import { readTicket, requestText, type Ticket } from "./ticket";

const ticket: Ticket = {
  key: "SHOP-12",
  projectKey: "SHOP",
  url: "https://jira.example.com/browse/SHOP-12",
  summary: "Customers can cancel an order",
  type: "Story",
  priority: "High",
  labels: ["orders", "checkout"],
  description: "As a customer I want to cancel an order.\r\n\r\n* Only before it is dispatched.",
};

function answer(status: number, body: unknown = {}) {
  return vi.fn(async () => new Response(JSON.stringify(body), { status }));
}

test("the request text starts with the key and the title of the ticket", () => {
  expect(requestText(ticket)).toBe(
    [
      "# SHOP-12: Customers can cancel an order",
      "",
      "Ticket: https://jira.example.com/browse/SHOP-12",
      "Type: Story. Priority: High. Labels: orders, checkout.",
      "",
      "As a customer I want to cancel an order.",
      "",
      "* Only before it is dispatched.",
      "",
    ].join("\n"),
  );
});

test("a ticket without a description is its title and its address", () => {
  expect(requestText({ ...ticket, description: "", type: "", priority: "", labels: [] })).toBe(
    "# SHOP-12: Customers can cancel an order\n\nTicket: https://jira.example.com/browse/SHOP-12\n",
  );
});

test("a mark that skips the pipeline is removed", () => {
  const text = requestText({ ...ticket, summary: "Fix the docs [skip ci]", description: "No pipeline please [CI SKIP] for this." });
  expect(text).not.toMatch(/skip ci|ci skip/i);
  expect(text.split("\n")[0]).toBe("# SHOP-12: Fix the docs");
  expect(text).toContain("No pipeline please  for this.");
});

test("a ticket is read with the session of the person", async () => {
  const fetcher = answer(200, {
    key: "SHOP-12",
    fields: { summary: "Customers can cancel an order", description: null, issuetype: { name: "Story" }, priority: null, labels: ["orders"] },
  });

  const read = await readTicket("https://jira.example.com", "SHOP-12", fetcher);

  expect(read).toEqual({ ...ticket, description: "", priority: "", labels: ["orders"] });
  const [url, init] = fetcher.mock.calls[0] as unknown as [string, RequestInit];
  expect(url).toBe("https://jira.example.com/rest/api/2/issue/SHOP-12?fields=summary,description,issuetype,priority,labels");
  expect(init.credentials).toBe("include");
});

test("a ticket that Jira does not give says why", async () => {
  const signedOut = await readTicket("https://jira.example.com", "SHOP-12", answer(401)).catch((e: Trouble) => e.problem);
  expect(signedOut).toEqual({
    message: "Sign in to Jira in this browser to read the ticket.",
    link: { label: "Sign in to Jira", url: "https://jira.example.com/login.jsp" },
  });

  const hidden = await readTicket("https://jira.example.com", "SHOP-12", answer(404)).catch((e: Trouble) => e.problem);
  expect(hidden).toEqual({ message: "Jira does not give the ticket SHOP-12: it does not exist, or you may not read it." });

  const down = await readTicket("https://jira.example.com", "SHOP-12", vi.fn(async () => Promise.reject(new TypeError("failed")))).catch(
    (e: Trouble) => e.problem,
  );
  expect(down).toEqual({ message: "Jira at https://jira.example.com cannot be reached." });
});
