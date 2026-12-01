const SPEC_URL =
  'https://github.com/ryanpzr/shopping-cart-api/blob/main/sdd/specs/business-rules.md';

/** The business rule a step proves, linking to the spec that defines it. */
export function RuleBadge({ rule }: { rule: string }) {
  return (
    <a
      href={SPEC_URL}
      target="_blank"
      rel="noreferrer"
      aria-label={`${rule} (opens the business rules spec in a new tab)`}
      className="rounded bg-indigo-100 px-1.5 py-0.5 font-mono text-xs text-indigo-800 hover:underline dark:bg-indigo-950 dark:text-indigo-200"
    >
      {rule}
    </a>
  );
}
