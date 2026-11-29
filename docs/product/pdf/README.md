# Product PDFs

The product docs as PDFs, to print, attach or send to someone who will not open GitHub.

| File | What it is | Pages |
| --- | --- | --- |
| [caller-whale-overview.pdf](caller-whale-overview.pdf) | Caller Whale on one page: the idea, the path of a lead, what a team gets, who it is for, and the state of each part. Its source is [one-page-overview.md](../simple/one-page-overview.md). | 1 |
| [caller-whale-simply.pdf](caller-whale-simply.pdf) | The simple pages together, pictures first: what Caller Whale is, who it is for, how it works, the main service and everything else, each with where it stands. Its sources are in [simple/](../simple/README.md). | 14 |
| [caller-whale-explained-simply.pdf](caller-whale-explained-simply.pdf) | Everything in plain words, for anyone: every part, a day with it, what is ready, the words we use and common questions, with a picture for every part. Its source is [explained-simply.md](../simple/explained-simply.md). | 17 |
| [caller-whale-product-guide.pdf](caller-whale-product-guide.pdf) | The whole product guide: the simple pages, every detailed page, a day with each role, where each part stands, the words we use, and every flow chart. | 51 |

## They are made from the Markdown

Never edit a PDF by hand. Change the Markdown, then build them again from the repository root:

```sh
node tools/docs-pdf.mjs
```

It needs Chrome or Edge (set `CHROME` to its path if it is not found) and an internet connection: the page loads `marked` and
Mermaid, pinned, from jsDelivr. `node tools/docs-pdf.mjs --html` writes only the HTML pages, to check in a browser first.

Rebuild the PDFs in the same pull request as any change to the pages they hold. The guide's parts and their order are the `BOOKS`
list at the top of [tools/docs-pdf.mjs](../../../tools/docs-pdf.mjs); a new product page or flow chart goes in there too.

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
check [where each part stands](../detailed/status.md) is still true, and remember that prices are drafts and are deliberately left out.
