import fs from "node:fs";
import path from "node:path";
import matter from "gray-matter";
import rehypePrettyCode from "rehype-pretty-code";
import rehypeSlug from "rehype-slug";
import rehypeStringify from "rehype-stringify";
import remarkGfm from "remark-gfm";
import remarkParse from "remark-parse";
import remarkRehype from "remark-rehype";
import { unified } from "unified";

// Docs are rendered at build time (static export). Nothing here runs in the browser.
const DOCS_DIR = path.join(process.cwd(), "content", "docs");
const BASE_PATH = process.env.SITE_BASE_PATH || "";

export type DocMeta = {
  slug: string;
  title: string;
  description: string;
  order: number;
};

export type Doc = DocMeta & { html: string };

function readMeta(file: string): DocMeta {
  const raw = fs.readFileSync(path.join(DOCS_DIR, file), "utf8");
  const { data } = matter(raw);
  if (
    typeof data.title !== "string" ||
    typeof data.description !== "string" ||
    typeof data.order !== "number"
  ) {
    throw new Error(
      `content/docs/${file} needs string title, string description and numeric order in its frontmatter`,
    );
  }
  return {
    slug: file.replace(/\.md$/, ""),
    title: data.title,
    description: data.description,
    order: data.order,
  };
}

/** All docs in sidebar order. */
export function listDocs(): DocMeta[] {
  return fs
    .readdirSync(DOCS_DIR)
    .filter((file) => file.endsWith(".md"))
    .map(readMeta)
    .sort((a, b) => a.order - b.order);
}

/** Renders one doc to HTML, or returns null when no file has that slug. */
export async function getDoc(slug: string): Promise<Doc | null> {
  if (!/^[a-z0-9-]+$/.test(slug)) return null;
  const file = path.join(DOCS_DIR, `${slug}.md`);
  if (!fs.existsSync(file)) return null;

  const meta = readMeta(`${slug}.md`);
  const { content } = matter(fs.readFileSync(file, "utf8"));

  const processor = unified()
    .use(remarkParse)
    .use(remarkGfm)
    .use(remarkRehype)
    .use(rehypeSlug)
    .use(rehypePrettyCode, {
      theme: { light: "github-light", dark: "github-dark" },
      keepBackground: false,
    })
    .use(rehypeStringify);

  const rendered = String(await processor.process(content));
  // Internal links are written as /docs/...; prefix them the same way next.config.mjs prefixes assets.
  const html = BASE_PATH
    ? rendered.replace(/href="\/(?!\/)/g, `href="${BASE_PATH}/`)
    : rendered;

  return { ...meta, html };
}
