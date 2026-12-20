"use client";

import { useState } from "react";

export default function CopyCommand({ command }: { command: string }) {
  const [copied, setCopied] = useState(false);

  async function copy() {
    try {
      await navigator.clipboard.writeText(command);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      // Clipboard can be blocked (insecure context, permissions). The command stays selectable.
    }
  }

  return (
    <div className="flex w-full max-w-xl items-stretch overflow-hidden rounded-md border border-line bg-code">
      <code className="flex-1 overflow-x-auto whitespace-nowrap px-4 py-3 font-mono text-sm text-ink">
        <span className="select-none text-accent">$ </span>
        {command}
      </code>
      <button
        type="button"
        onClick={copy}
        className="border-l border-line px-4 font-mono text-xs text-muted transition-colors hover:text-ink"
      >
        {copied ? "Copied" : "Copy"}
      </button>
    </div>
  );
}
