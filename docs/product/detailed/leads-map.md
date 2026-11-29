# Leads map

The leads on a map, so a team can plan calls and visits by area.

**State:** in progress, not finished. The map is in the desktop and web apps (`apps/crm/src/LeadsMap.jsx`, `PropertyMap.jsx`), on
OpenStreetMap's tiles. The server service for exact locations, reverse lookups and "leads near here" (`scaffolds/leads-map`) is a
scaffold.

## What a person does

- Open the map, like a property search map: a pin for every lead they may see, and beside it a list of what is in view. Moving
  the map changes the list.
- Zoomed out, nearby pins are grouped into a count. Do-not-call leads are marked.
- Point at a card to light its pin; pick a pin to bring its card forward: owner, address, stage.
- On a lead's own page, see where its property is.

A lead is placed from its own coordinates, from its address (looked up once, when asked), or at once and roughly from its ZIP
code's centre, marked "approximate".

## What it does not do yet

- **Exact locations** for every address, worked out on the server: planned (scaffold).
- **"Leads near here"** search: planned (scaffold).
- **Drawing an area** and turning it into a call list: planned.

## In the older Lists desktop app

The Lists app (`apps/lists-desktop`) shows areas a list covers, property pictures, and the FEMA flood zone of a property when its
coordinates are known. Only the coordinates are sent to FEMA.
