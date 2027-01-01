import Link from "next/link";
import type { ReactNode } from "react";
import CopyCommand from "@/components/CopyCommand";
import HeroGraph from "@/components/HeroGraph";
import Tabs, { type TabItem } from "@/components/Tabs";
import ThemeToggle from "@/components/ThemeToggle";
import { showcase } from "@/lib/showcase";

const REPO = "https://github.com/mukkss/CodeGraph_CLI";
const INSTALL_CMD = "go install github.com/mukkss/CodeGraph_CLI/codegraph@latest";

const stats = [
  { value: "12", label: "languages indexed with tree-sitter" },
  { value: "13", label: "documented commands" },
  { value: "8", label: "MCP tools for AI IDEs" },
  { value: "5", label: "export formats" },
  { value: "250+", label: "unit tests" },
];

const features = [
  {
    title: "Indexing",
    body: "Parses 12 languages with tree-sitter and stores symbols and calls in SQLite. Incremental builds re-parse only files whose SHA-256 hash changed.",
  },
  {
    title: "Callers and callees",
    body: "trace shows who calls a symbol and what it calls, one level deep or transitively with --full.",
  },
  {
    title: "Impact of a change",
    body: "audit --diff <base-ref> reports the symbols and callers touched by the changes since a base ref, including uncommitted work with --include-worktree.",
  },
  {
    title: "Shortest path",
    body: "path finds the shortest call chain between two symbols, following calls in one direction or both.",
  },
  {
    title: "Dead code",
    body: "deadcode lists symbols with no inbound call or reference edges.",
  },
  {
    title: "Task context",
    body: "context \"<task>\" builds a compact summary of the relevant files and symbols for an AI prompt.",
  },
  {
    title: "Export",
    body: "Writes the graph as interactive HTML, JSON, GraphML, SVG or Cypher.",
  },
  {
    title: "MCP server",
    body: "serve runs an MCP server over stdio. serve --watch rebuilds in the background as files change.",
  },
];

const steps = [
  {
    name: "Scan",
    body: "Walks the repository, respects ignore rules and hashes each source file.",
  },
  {
    name: "Parse",
    body: "Runs tree-sitter grammars to extract symbols, locations and call sites. Only changed files are parsed again.",
  },
  {
    name: "Store",
    body: "Writes the graph to SQLite in .codegraph/graph.db, with FTS5 for name search.",
  },
  {
    name: "Query",
    body: "Answers from the CLI or through the MCP server, so an AI assistant can ask the same questions directly.",
  },
];

const mcpTools = [
  ["query_symbols", "List indexed symbols, optionally filtered by name."],
  ["get_callers", "Symbols that call the given symbol."],
  ["get_callees", "Symbols that the given symbol calls."],
  ["get_impact_radius", "Direct and transitive callers. Useful before a refactor."],
  ["list_files", "Indexed files with their detected language."],
  ["get_context", "Task-scoped summary, the same output as codegraph context."],
  ["find_path", "Shortest call chain between two symbols."],
  ["detect_drift", "Cycles, god files and coupling against the previous snapshot."],
];

const mcpConfig = `{
  "mcpServers": {
    "codegraph": {
      "command": "/absolute/path/to/codegraph",
      "args": ["serve"],
      "env": {}
    }
  }
}`;

function Pre({ children }: { children: string }) {
  return (
    <pre className="overflow-x-auto rounded-md border border-line bg-code p-4 font-mono text-sm leading-relaxed text-ink">
      <code>{children}</code>
    </pre>
  );
}

function Section({
  id,
  eyebrow,
  title,
  children,
}: {
  id?: string;
  eyebrow: string;
  title: string;
  children: ReactNode;
}) {
  return (
    <section id={id} className="scroll-mt-20 border-t border-line">
      <div className="mx-auto w-full max-w-6xl px-4 py-16 sm:px-6 md:py-20">
        <p className="font-mono text-xs uppercase tracking-widest text-accent">{eyebrow}</p>
        <h2 className="mt-3 max-w-3xl text-3xl font-semibold leading-tight sm:text-4xl">
          {title}
        </h2>
        <div className="mt-10">{children}</div>
      </div>
    </section>
  );
}

const showcaseTabs: TabItem[] = showcase.map((item) => ({
  id: item.id,
  label: item.command.replace(/^codegraph /, "").split(" ")[0],
  content: (
    <div className="space-y-4">
      <p className="font-mono text-sm text-muted">
        <span className="text-accent">$ </span>
        {item.command}
      </p>
      {item.note ? <p className="text-sm text-muted">{item.note}</p> : null}
      {item.text ? (
        <>
          <Pre>{item.text}</Pre>
          {item.truncated > 0 ? (
            <p className="text-xs text-muted">
              Output shortened for display: {item.truncated} more line
              {item.truncated === 1 ? "" : "s"} omitted.
            </p>
          ) : null}
        </>
      ) : null}
    </div>
  ),
}));

const installTabs: TabItem[] = [
  {
    id: "go-install",
    label: "go install",
    content: (
      <div className="space-y-4">
        <Pre>{INSTALL_CMD}</Pre>
        <p className="text-sm text-muted">
          Builds the binary into $GOBIN or $GOPATH/bin. Requires Go 1.25 or newer. Binaries
          installed this way report the version as <code>dev</code>.
        </p>
      </div>
    ),
  },
  {
    id: "source",
    label: "From source",
    content: (
      <div className="space-y-4">
        <Pre>{`git clone https://github.com/mukkss/CodeGraph_CLI.git
cd CodeGraph_CLI/codegraph
go build -o codegraph .
sudo mv codegraph /usr/local/bin/
codegraph version`}</Pre>
        <p className="text-sm text-muted">
          Requires Go 1.25 or newer and a C toolchain (the build uses CGO for tree-sitter).
          The main package is in <code>codegraph/</code>, so build from that directory.
        </p>
      </div>
    ),
  },
  {
    id: "release",
    label: "Release binary",
    content: (
      <div className="space-y-4">
        <Pre>{`# replace <version> with the release you downloaded from the Releases page
# <os>_<arch> is linux_amd64, darwin_arm64 or darwin_amd64
# on macOS, use: shasum -a 256 -c checksums.txt --ignore-missing
sha256sum -c checksums.txt --ignore-missing
tar -xzf codegraph_<version>_<os>_<arch>.tar.gz`}</Pre>
        <p className="text-sm text-muted">
          Verify the archive against <code>checksums.txt</code>, extract it, then move the{" "}
          <code>codegraph</code> binary onto your PATH. Release archives are built for Linux
          amd64 and macOS (Apple Silicon and Intel). Other platforms need a source build. Once installed,{" "}
          <code>codegraph version --update</code> can update the binary.
        </p>
      </div>
    ),
  },
];

export default function Home() {
  return (
    <>
      <header className="sticky top-0 z-10 border-b border-line bg-bg/90 backdrop-blur">
        <nav className="mx-auto flex w-full max-w-6xl items-center justify-between px-4 py-3 sm:px-6">
          <a href="#top" className="font-mono text-sm font-semibold tracking-tight">
            codegraph
          </a>
          <div className="flex items-center gap-5 text-sm text-muted">
            <Link href="/docs/" className="hover:text-ink">
              Docs
            </Link>
            <a href="#install" className="hover:text-ink">
              Install
            </a>
            <a href={REPO} className="hover:text-ink" rel="noopener noreferrer">
              GitHub
            </a>
            <ThemeToggle />
          </div>
        </nav>
      </header>

      <main id="top">
        {/* 2. Hero */}
        <div className="mx-auto grid w-full max-w-6xl items-center gap-12 px-4 pb-20 pt-16 sm:px-6 md:grid-cols-2 md:pb-24 md:pt-24">
          <div>
            <h1 className="text-4xl font-semibold leading-[1.05] tracking-tight sm:text-5xl lg:text-6xl">
              See how your code connects before you change it.
            </h1>
            <p className="mt-6 max-w-xl text-lg leading-relaxed text-muted">
              CodeGraph is a command-line tool that parses a repository with tree-sitter,
              stores its call graph in SQLite, and answers who calls what, what a change would
              affect, and what an AI assistant needs to know for a task.
            </p>
            <div className="mt-8 flex flex-col gap-4">
              <CopyCommand command={INSTALL_CMD} />
              <div className="flex flex-wrap gap-3">
                <Link
                  href="/docs/quick-start/"
                  className="inline-flex items-center rounded-md bg-accent px-4 py-2 text-sm font-medium text-accent-ink hover:opacity-90"
                >
                  Get started
                </Link>
                <a
                  href={REPO}
                  rel="noopener noreferrer"
                  className="inline-flex items-center rounded-md border border-line px-4 py-2 text-sm font-medium text-ink hover:bg-surface"
                >
                  View on GitHub
                </a>
              </div>
            </div>
          </div>
          <div className="mx-auto w-full max-w-md">
            <HeroGraph />
          </div>
        </div>

        {/* 3. Stats */}
        <div className="border-y border-line bg-surface">
          <dl className="mx-auto grid w-full max-w-6xl grid-cols-2 gap-px px-4 sm:px-6 md:grid-cols-5">
            {stats.map((s) => (
              <div key={s.label} className="py-6 md:px-4">
                <dd className="font-mono text-3xl font-semibold text-accent">{s.value}</dd>
                <dt className="mt-1 text-sm text-muted">{s.label}</dt>
              </div>
            ))}
          </dl>
        </div>

        {/* 4. Features */}
        <Section eyebrow="Features" title="Questions about a codebase, answered from its graph.">
          <div className="grid gap-px overflow-hidden rounded-lg border border-line bg-line sm:grid-cols-2 lg:grid-cols-4">
            {features.map((f) => (
              <div key={f.title} className="bg-surface p-6">
                <h3 className="text-base font-semibold">{f.title}</h3>
                <p className="mt-2 text-sm leading-relaxed text-muted">{f.body}</p>
              </div>
            ))}
          </div>
        </Section>

        {/* 5. How it works */}
        <Section eyebrow="How it works" title="Four steps from source files to answers.">
          <ol className="grid gap-6 md:grid-cols-4">
            {steps.map((s, i) => (
              <li key={s.name} className="border-l border-line pl-5">
                <p className="font-mono text-xs text-accent">0{i + 1}</p>
                <h3 className="mt-1 text-lg font-semibold">{s.name}</h3>
                <p className="mt-2 text-sm leading-relaxed text-muted">{s.body}</p>
              </li>
            ))}
          </ol>
        </Section>

        {/* 6. Command showcase */}
        <Section
          id="commands"
          eyebrow="Commands"
          title="Real output from this repository."
        >
          <p className="mb-8 max-w-3xl text-muted">
            Each example was run against the CodeGraph source itself.
          </p>
          <Tabs items={showcaseTabs} />
        </Section>

        {/* 7. MCP */}
        <Section eyebrow="MCP" title="Let an AI IDE query the graph directly.">
          <div className="grid gap-10 lg:grid-cols-2">
            <div className="space-y-5">
              <p className="text-muted">
                Run <code className="font-mono text-ink">codegraph install</code> in an indexed
                repository to write a <code className="font-mono text-ink">.mcp.json</code> that
                starts <code className="font-mono text-ink">codegraph serve</code>. To configure
                a client by hand, use the entry below. Use an absolute path to the binary.
              </p>
              <Pre>{mcpConfig}</Pre>
            </div>
            <div className="overflow-hidden rounded-lg border border-line">
              <table className="w-full text-left text-sm">
                <thead className="bg-surface text-muted">
                  <tr>
                    <th className="px-4 py-3 font-medium">Tool</th>
                    <th className="px-4 py-3 font-medium">What it returns</th>
                  </tr>
                </thead>
                <tbody>
                  {mcpTools.map(([name, desc]) => (
                    <tr key={name} className="border-t border-line">
                      <td className="px-4 py-3 align-top font-mono text-accent">{name}</td>
                      <td className="px-4 py-3 text-muted">{desc}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </Section>

        {/* 8. Install */}
        <Section id="install" eyebrow="Install" title="Pick the route that fits your machine.">
          <Tabs items={installTabs} />
          <ul className="mt-8 grid gap-2 text-sm text-muted md:grid-cols-2">
            <li>Release binaries cover Linux amd64 and macOS only.</li>
            <li>Source builds need Go 1.25 or newer and a C toolchain.</li>
            <li>
              Ollama is optional. It is needed only for <code className="font-mono text-ink">search</code>{" "}
              and <code className="font-mono text-ink">build --embed</code>, with the
              nomic-embed-text model.
            </li>
            <li>Run codegraph init, then codegraph build, inside the repository you want to analyze.</li>
          </ul>
        </Section>

        {/* 9. Limitations */}
        <Section eyebrow="Limitations" title="What the graph cannot tell you.">
          <div className="rounded-lg border border-line bg-surface p-6 md:p-8">
            <ul className="list-disc space-y-3 pl-5 text-muted">
              <li>
                Calls are resolved from source text with static analysis. Calls made through
                reflection, dynamic dispatch or generated code may not appear.
              </li>
              <li>
                The security scan in <code className="font-mono text-ink">audit</code> matches
                names. It is a starting point for review, not a substitute for one.
              </li>
              <li>
                Semantic search needs a local Ollama server. Without it, the commands that
                depend on embeddings do not run.
              </li>
            </ul>
          </div>
        </Section>
      </main>

      {/* 10. Footer */}
      <footer className="border-t border-line">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-4 px-4 py-8 text-sm text-muted sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <p>CodeGraph CLI is released under the MIT License.</p>
          <a href={REPO} rel="noopener noreferrer" className="hover:text-ink">
            github.com/mukkss/CodeGraph_CLI
          </a>
        </div>
      </footer>
    </>
  );
}
