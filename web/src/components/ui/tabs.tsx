import type { KeyboardEvent, ReactNode } from "react";
import type { LucideIcon } from "lucide-react";
import { nextTabIndex } from "../../lib/tabs";
import { cn } from "../../lib/utils";

const tabId = (id: string, key: string) => `${id}-tab-${key}`;
const panelId = (id: string, key: string) => `${id}-panel-${key}`;

export interface TabItem<T extends string> { key: T; label: ReactNode; icon?: LucideIcon }

/**
 * Tab bar following the ARIA tabs pattern: roving tabIndex, Left/Right/Home/End move to a tab
 * and select it. `id` ties it to its <TabPanel> (pass the same value, e.g. from useId()).
 */
export function Tabs<T extends string>({ id, tabs, value, onChange, label, className, tabClassName, iconClassName = "h-3.5 w-3.5" }: {
  id: string; tabs: readonly TabItem<T>[]; value: T; onChange: (key: T) => void; label: string;
  className?: string; tabClassName?: string; iconClassName?: string;
}) {
  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
    const to = nextTabIndex(e.key, tabs.findIndex((x) => x.key === value), tabs.length);
    if (to === null) return;
    e.preventDefault();
    onChange(tabs[to].key);
    e.currentTarget.querySelectorAll<HTMLElement>('[role="tab"]')[to]?.focus();
  };
  return (
    <div role="tablist" aria-label={label} onKeyDown={onKeyDown} className={cn("flex gap-1 border-b border-line", className)}>
      {tabs.map(({ key, label: l, icon: Icon }) => (
        <button key={key} type="button" role="tab" id={tabId(id, key)} aria-selected={value === key} aria-controls={panelId(id, key)}
          tabIndex={value === key ? 0 : -1} onClick={() => onChange(key)}
          className={cn(tabClassName ?? "-mb-px flex items-center gap-2 border-b-2 px-3.5 py-2.5 text-sm font-medium transition",
            value === key ? "border-brand text-fg" : "border-transparent text-fg-subtle hover:text-fg")}>
          {Icon && <Icon className={iconClassName} aria-hidden />}{l}
        </button>
      ))}
    </div>
  );
}

/** The content of the selected tab; render it only for the selected key. */
export function TabPanel({ id, tab, className, children }: { id: string; tab: string; className?: string; children: ReactNode }) {
  return <div role="tabpanel" id={panelId(id, tab)} aria-labelledby={tabId(id, tab)} className={className}>{children}</div>;
}
