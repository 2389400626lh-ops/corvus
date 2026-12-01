export interface AlertHistorySearchItem {
  title: string;
  message: string;
  rule: string;
  results?: readonly { channel: string }[];
}

export function filterAlertHistory<T extends AlertHistorySearchItem>(
  items: readonly T[],
  query: string,
  ruleName: (rule: string) => string,
): T[] {
  const normalizedQuery = query.trim().toLowerCase();
  if (!normalizedQuery) return [...items];

  return items.filter((item) => [
    item.title,
    item.message,
    ruleName(item.rule),
    ...(item.results ?? []).map((result) => result.channel),
  ].some((value) => value.toLowerCase().includes(normalizedQuery)));
}
