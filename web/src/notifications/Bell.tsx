import { Link } from "../ui/Link";

interface BellProps {
  /** How many notifications the person did not read. */
  news: number;
  /** The list of the notifications is open. */
  open: boolean;
}

/** The bell of the header: it opens the notifications, and a mark says that some are new. */
export function Bell({ news, open }: BellProps) {
  return (
    <Link to={open ? "/" : "/notifications"} className="round bell" current={open} label={news > 0 ? `Notifications, ${news} new` : "Notifications"}>
      <svg width="18" height="18" viewBox="0 0 18 18" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M4.5 7.5a4.5 4.5 0 019 0c0 4 1.5 5 1.5 5h-12s1.5-1 1.5-5zM7.5 15a1.6 1.6 0 003 0" />
      </svg>
      {news > 0 && <span className="bell-new" />}
    </Link>
  );
}
