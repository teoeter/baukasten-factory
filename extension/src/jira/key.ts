// The key of the ticket that a page of Jira shows.

const key = "[A-Z][A-Z0-9_]+-[0-9]+";
const inPath = new RegExp(`/(?:browse|issues)/(${key})(?:[/?#]|$)`);
const exact = new RegExp(`^${key}$`);

/** The key of the ticket of the page at href, or null when the page shows no single ticket. */
export function keyOf(href: string, doc?: Document): string | null {
  let url: URL;
  try {
    url = new URL(href);
  } catch {
    return null;
  }
  // A board and the issue search name the open ticket in the query.
  const selected = url.searchParams.get("selectedIssue");
  if (selected !== null && exact.test(selected)) {
    return selected;
  }
  const found = inPath.exec(url.pathname);
  if (found) {
    return found[1];
  }
  // The page of a ticket of Jira Data Center names its key in a meta tag.
  const meta = doc?.querySelector('meta[name="ajs-issue-key"]')?.getAttribute("content") ?? "";
  return exact.test(meta) ? meta : null;
}

/** The key of the project of a ticket: SHOP for SHOP-12. */
export function projectOf(ticketKey: string): string {
  return ticketKey.slice(0, ticketKey.lastIndexOf("-"));
}
