/**
 * Index of the tab that should get focus after `key` is pressed on the tab at `current`,
 * following the ARIA tabs pattern (Left/Right wrap around, Home/End jump to the ends).
 * Returns null when the key does not move between tabs.
 */
export function nextTabIndex(key: string, current: number, count: number): number | null {
  if (count <= 0 || current < 0 || current >= count) return null;
  switch (key) {
    case "ArrowRight": return (current + 1) % count;
    case "ArrowLeft": return (current - 1 + count) % count;
    case "Home": return 0;
    case "End": return count - 1;
    default: return null;
  }
}
