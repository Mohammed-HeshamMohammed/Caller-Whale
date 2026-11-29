# Docs

The product docs, flow charts and PDFs. How they are built: [product PDFs](../../product/pdf/README.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DOC-06 | Keep every page true to the code: when a part changes state, change its page, its chart and the PDFs in the same change | — | [Product](../../product/README.md) | Mohammed | | open |

## Built, needs work and review

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DOC-01 | The simple product pages, pictures first, with a PDF each and all in one | — | [simple/](../../product/simple/README.md) | Mohammed | | built |
| DOC-02 | The detailed product pages, every rule and its state, pictures first, with a PDF each and all in one | — | [detailed/](../../product/detailed/README.md) | Mohammed | | built |
| DOC-03 | Flow charts, simple and detailed, each with a PDF and all in one | — | [Flow charts](../../flow-charts/README.md) | Mohammed | | built |
| DOC-04 | The PDF tool: colours by meaning, diagrams drawn large enough to read | — | `tools/docs-pdf.mjs` | Mohammed | | built |
| DOC-05 | Every page says plainly that nothing is finished yet, and no page carries a creation date | — | [Where each part stands](../../product/detailed/status.md) | Mohammed | | built |
| DOC-07 | Tasks, simple and detailed, with a PDF each and all in one; the simple pages made from the lists by `tools/docs-tasks.py` | — | [Tasks](../README.md) | Mohammed | | built |
| DOC-08 | Every task checked against the code: built tasks name the code that shows them, partly built tasks say what is left | — | `docs/tasks/detailed/` | Mohammed | | built |
