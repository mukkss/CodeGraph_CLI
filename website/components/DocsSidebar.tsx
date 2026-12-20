import Link from "next/link";
import type { DocMeta } from "@/lib/docs";

export default function DocsSidebar({ docs, current }: { docs: DocMeta[]; current: string }) {
  return (
    <nav aria-label="Docs" className="text-sm">
      <p className="font-mono text-xs uppercase tracking-widest text-muted">Docs</p>
      <ul className="mt-4 space-y-1">
        {docs.map((doc) => {
          const active = doc.slug === current;
          return (
            <li key={doc.slug}>
              <Link
                href={`/docs/${doc.slug}/`}
                aria-current={active ? "page" : undefined}
                className={`block rounded-md px-3 py-1.5 transition-colors ${
                  active ? "bg-surface font-medium text-ink" : "text-muted hover:text-ink"
                }`}
              >
                {doc.title}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
