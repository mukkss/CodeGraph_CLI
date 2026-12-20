import Link from "next/link";
import ThemeToggle from "@/components/ThemeToggle";

const REPO = "https://github.com/mukkss/CodeGraph_CLI";

export default function SiteHeader() {
  return (
    <header className="sticky top-0 z-10 border-b border-line bg-bg/90 backdrop-blur">
      <nav className="mx-auto flex w-full max-w-6xl items-center justify-between px-4 py-3 sm:px-6">
        <Link href="/" className="font-mono text-sm font-semibold tracking-tight">
          codegraph
        </Link>
        <div className="flex items-center gap-5 text-sm text-muted">
          <Link href="/docs/" className="hover:text-ink" aria-current="page">
            Docs
          </Link>
          <a href={REPO} className="hover:text-ink" rel="noopener noreferrer">
            GitHub
          </a>
          <ThemeToggle />
        </div>
      </nav>
    </header>
  );
}
