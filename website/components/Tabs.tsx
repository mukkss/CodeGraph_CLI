"use client";

import { useId, useState, type ReactNode } from "react";

export type TabItem = { id: string; label: string; content: ReactNode };

export default function Tabs({ items }: { items: TabItem[] }) {
  const [active, setActive] = useState(items[0]?.id);
  const baseId = useId();
  const current = items.find((item) => item.id === active) ?? items[0];

  return (
    <div>
      <div role="tablist" className="flex flex-wrap gap-2 border-b border-line">
        {items.map((item) => {
          const selected = item.id === current.id;
          return (
            <button
              key={item.id}
              type="button"
              role="tab"
              id={`${baseId}-${item.id}-tab`}
              aria-selected={selected}
              aria-controls={`${baseId}-${item.id}-panel`}
              onClick={() => setActive(item.id)}
              className={`-mb-px border-b-2 px-3 py-2 font-mono text-sm transition-colors ${
                selected
                  ? "border-accent text-ink"
                  : "border-transparent text-muted hover:text-ink"
              }`}
            >
              {item.label}
            </button>
          );
        })}
      </div>
      <div
        role="tabpanel"
        id={`${baseId}-${current.id}-panel`}
        aria-labelledby={`${baseId}-${current.id}-tab`}
        className="pt-5"
      >
        {current.content}
      </div>
    </div>
  );
}
