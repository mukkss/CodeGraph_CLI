import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import DocsSidebar from "@/components/DocsSidebar";
import SiteHeader from "@/components/SiteHeader";
import { getDoc, listDocs } from "@/lib/docs";

type Props = { params: Promise<{ slug?: string[] }> };

// /docs/ shows the introduction; every other doc lives at /docs/<slug>/.
const INDEX_SLUG = "introduction";

export function generateStaticParams() {
  return [{ slug: [] }, ...listDocs().map((doc) => ({ slug: [doc.slug] }))];
}

function resolveSlug(slug: string[] | undefined): string | null {
  if (!slug || slug.length === 0) return INDEX_SLUG;
  if (slug.length > 1) return null;
  return slug[0];
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const name = resolveSlug(slug);
  const doc = name ? await getDoc(name) : null;
  if (!doc) return {};
  return { title: `${doc.title} | CodeGraph docs`, description: doc.description };
}

export default async function DocsPage({ params }: Props) {
  const { slug } = await params;
  const name = resolveSlug(slug);
  const doc = name ? await getDoc(name) : null;
  if (!doc) notFound();

  const docs = listDocs();
  const index = docs.findIndex((d) => d.slug === doc.slug);
  const prev = index > 0 ? docs[index - 1] : null;
  const next = index < docs.length - 1 ? docs[index + 1] : null;

  return (
    <>
      <SiteHeader />
      <div className="mx-auto grid w-full max-w-6xl gap-10 px-4 py-10 sm:px-6 md:grid-cols-[200px_minmax(0,1fr)] md:py-14">
        <aside className="md:sticky md:top-20 md:self-start">
          <DocsSidebar docs={docs} current={doc.slug} />
        </aside>
        <article className="min-w-0 max-w-3xl">
          <p className="font-mono text-xs uppercase tracking-widest text-accent">Docs</p>
          <h1 className="mt-3 text-3xl font-semibold leading-tight sm:text-4xl">{doc.title}</h1>
          <p className="mt-3 text-lg text-muted">{doc.description}</p>
          <div className="doc-prose mt-10" dangerouslySetInnerHTML={{ __html: doc.html }} />
          <nav
            aria-label="Previous and next"
            className="mt-16 grid gap-4 border-t border-line pt-8 sm:grid-cols-2"
          >
            {prev ? (
              <Link href={`/docs/${prev.slug}/`} className="rounded-md border border-line p-4 hover:bg-surface">
                <span className="block font-mono text-xs uppercase tracking-widest text-muted">Previous</span>
                <span className="mt-1 block font-medium text-ink">{prev.title}</span>
              </Link>
            ) : (
              <span />
            )}
            {next ? (
              <Link
                href={`/docs/${next.slug}/`}
                className="rounded-md border border-line p-4 text-right hover:bg-surface sm:col-start-2"
              >
                <span className="block font-mono text-xs uppercase tracking-widest text-muted">Next</span>
                <span className="mt-1 block font-medium text-ink">{next.title}</span>
              </Link>
            ) : null}
          </nav>
        </article>
      </div>
    </>
  );
}
