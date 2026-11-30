# Product PDFs

The product guide as a PDF, to print, attach or send to someone who will not open GitHub.

| File | What it is |
| --- | --- |
| [product-guide.pdf](product-guide.pdf) | The whole product guide: the at-a-glance pages, every in-depth page, a day with each role, where each part stands, the words we use, and every flow chart. |

The at-a-glance PDFs (the one-page overview, one PDF per at-a-glance page, and the at-a-glance pages together) are in
[at-a-glance PDFs](at-a-glance/README.md). The in-depth PDFs (one per in-depth page, and all of them together) are in
[in-depth PDFs](in-depth/README.md).

Each of the "all of them" PDFs also has an all-in-one Markdown page next to its folder's pages (`all-in-one.md`), written by
the same tool from the same pages; the product guide's is [all-in-one.md](../../1-product/what-it-is/all-in-one.md).

## They are made from the Markdown

Never edit a PDF by hand. Change the Markdown, then build them again from the repository root:

```sh
node tools/docs-pdf.mjs
```

It needs Chrome or Edge (set `CHROME` to its path if it is not found) and an internet connection: the page loads `marked` and
Mermaid, pinned, from jsDelivr. `node tools/docs-pdf.mjs --html` writes only the HTML pages, to check in a browser first.

Rebuild the PDFs in the same pull request as any change to the pages they hold. Every PDF, where it goes, and the parts in it are the `BOOKS` list at the top of
[tools/docs-pdf.mjs](../../../tools/docs-pdf.mjs); a new product page or flow chart goes in there too.

## Links that work anywhere

PDFs are sent around and saved anywhere, so a link never points at a file beside the PDF. A link to a page in the same PDF
jumps to it. A link to any other page opens it on GitHub; when that page has its own PDF, the link opens that PDF and the
PDF is also named in words, by title and file name: "CRM (PDF: *Caller Whale: CRM*, crm.pdf)". Web addresses stay as links.

## How the PDFs are laid out

- **Every diagram stays readable.** A diagram that would have to shrink on an A4 page gets a page of its own: A4 turned
  sideways, or, when that is still too small, a page cut to the diagram's full size. The PDFs are read on screens, so a
  page can be any size.
- **Mind maps print as trees** growing down the page, one colour per branch, so long labels never run over each other.
- **Things are said once.** "Nothing is finished yet" is said once, under the first title. The cover holds only the title. The colour
  lines under diagrams are gathered into one colour key at the start. The bold line under a page's title is left out, and
  a heading over a diagram becomes the diagram's own title, or is left out when the diagram has one. When a diagram gets a page of its own, the title and short text before it go on that page too.
- **No page is left nearly empty.** Chrome counts the pages first, laying the text out in page-tall columns:
  - A short part shares a page with the part before or after it.
  - A short part, or a little text, next to a diagram's own page goes on that page, which grows to hold it.
  - Short tables are kept whole on one page.
  - When a run of pages would end on a nearly empty page, those pages are printed a little taller, so the last bit moves up.

  After printing, the build reads from the PDF where each run of pages really ends. If one still ends nearly empty, the
  build prints that PDF again with taller pages.
- **Text is never shrunk.** Long words, paths and code wrap inside the page. Anything wider than the page would make Chrome
  print every page of that PDF smaller.

The Markdown pages keep all of these for reading on GitHub.

## Colours in the diagrams

Flowchart boxes are coloured by meaning, with `classDef` lines at the end of each diagram, so the colours show on GitHub too:

| Colour | Means |
| --- | --- |
| Blue | A step |
| Green (`good`) | Goes out, won, a good outcome |
| Red (`stop`) | Blocked, refused, lost |
| Amber (`wait`) | Waiting, planned, later |
| Purple (`ask`) | A question or a check |
| Teal (`person`) | A person |
| Navy (`hub`) | The centre of a picture |

Copy the `classDef` block from any diagram into a new one, and list the boxes with `class A,B good`. Mind maps and timelines take
their colours from the theme in [tools/docs-pdf.mjs](../../../tools/docs-pdf.mjs).

## Before sending one outside

The PDFs say how far each part has got, honestly: nothing is finished or launched yet. Before one goes to a customer or partner,
check [where each part stands](../../1-product/what-it-is/in-depth/status.md) is still true, and remember that prices are drafts and are deliberately left out.
