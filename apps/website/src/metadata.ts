import { faqs } from "./pricing/content.ts";
import { notFoundRoute, routes } from "./routes.ts";
import { resolveSiteOrigin, site } from "./site.ts";

const routeByKey = (key: string) => routes.find(route => route.key === key) || notFoundRoute;

/** What a page tells search engines and link previews. `indexable: false` (a preview or staging build) blocks every page. */
export interface Metadata {
  title: string;
  description: string;
  canonical: string;
  robots: string;
  openGraph: Record<string, string>;
  jsonLd: Record<string, unknown> | null;
  /** The website's server puts this page's own card in when it is sent (an invitation link's name and message, nginx.conf). */
  serverCard?: boolean;
}

export function metadataFor(key: string, { origin = site.origin, indexable = true }: { origin?: string; indexable?: boolean } = {}): Metadata {
  const route = routeByKey(key);
  const base = resolveSiteOrigin(origin);
  const url = base + (route.key === "notfound" ? "/" : route.path);
  const index = indexable && route.indexable;
  const meta: Metadata = {
    title: route.title,
    description: route.description,
    canonical: url,
    robots: index ? "index, follow" : "noindex, nofollow",
    openGraph: { type: "website", site_name: site.name, title: route.ogTitle || route.title, description: route.ogDescription || route.description, url,
      ...(route.ogImage ? { image: base + route.ogImage, "image:width": "1200", "image:height": "630", "image:alt": route.ogTitle || route.title } : {}) },
    jsonLd: null,
    serverCard: route.serverCard,
  };
  if (route.indexable) {
    const graph: Record<string, unknown>[] = [
      { "@type": "Organization", "@id": base + "/#organization", name: site.name, url: base + "/", logo: base + "/favicon.svg" },
      { "@type": "WebSite", "@id": base + "/#website", name: site.name, url: base + "/", inLanguage: "en", publisher: { "@id": base + "/#organization" } },
      { "@type": "WebPage", "@id": url + "#webpage", url, name: route.title, description: route.description, inLanguage: "en", isPartOf: { "@id": base + "/#website" } },
    ];
    if (route.key === "pricing") {
      graph.push({
        "@type": "FAQPage",
        mainEntity: faqs.map(({ q, a }) => ({ "@type": "Question", name: q, acceptedAnswer: { "@type": "Answer", text: a } })),
      });
    }
    meta.jsonLd = { "@context": "https://schema.org", "@graph": graph };
  }
  return meta;
}

const escape = (text: unknown) => String(text).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

/** The <head> markup for a page, written into the HTML when the pages are built. */
export function renderMetadata(meta: Metadata) {
  const ogTag = (name: string, value: string) => `<meta property="og:${name}" content="${escape(value)}" />`;
  const own = ["title", "description"];
  // A page with a server card (an invitation link): the server asks for the link's card and sends it in place of the page's own
  // title and description; nothing found, the page's own are sent. It has no canonical address and no og:url, since link previewers
  // would fetch that plain address instead of the link they were given.
  const og = Object.entries(meta.openGraph).filter(([name]) => !(meta.serverCard && (own.includes(name) || name === "url"))).map(([name, value]) => ogTag(name, value));
  const words = [`<meta name="description" content="${escape(meta.description)}" />`, ...(meta.serverCard ? own.map(name => ogTag(name, meta.openGraph[name])) : [])];
  return [
    `<title>${escape(meta.title)}</title>`,
    ...(meta.serverCard
      ? ['<!--# include virtual="/_invite_card?$args" set="invite_card" -->', '<!--# if expr="$invite_card" --><!--# echo var="invite_card" encoding="none" --><!--# else -->', ...words, "<!--# endif -->"]
      : words),
    `<meta name="robots" content="${meta.robots}" />`,
    ...(meta.serverCard ? [] : [`<link rel="canonical" href="${escape(meta.canonical)}" />`]),
    ...og,
    `<meta name="twitter:card" content="${meta.openGraph.image ? "summary_large_image" : "summary"}" />`,
    // Data inside a JSON script cannot close the tag: "<" is escaped.
    ...(meta.jsonLd ? [`<script type="application/ld+json">${JSON.stringify(meta.jsonLd).replace(/</g, "\\u003c")}</script>`] : []),
  ].join("\n    ");
}

/** In the browser, moving between pages changes the title, description and canonical address as the prerendered page would have had them. */
export function applyMetadata(meta: Metadata) {
  document.title = meta.title;
  const set = (selector: string, make: () => Element, attribute: string, value: string) => {
    let element = document.head.querySelector(selector);
    if (!element) {
      element = make();
      document.head.append(element);
    }
    element.setAttribute(attribute, value);
  };
  const tag = (name: string, value: string) => {
    const element = document.createElement("meta");
    element.setAttribute("name", name);
    element.setAttribute("content", value);
    return element;
  };
  set('meta[name="description"]', () => tag("description", ""), "content", meta.description);
  set('meta[name="robots"]', () => tag("robots", ""), "content", meta.robots);
  set('link[rel="canonical"]', () => Object.assign(document.createElement("link"), { rel: "canonical" }), "href", meta.canonical);
}
