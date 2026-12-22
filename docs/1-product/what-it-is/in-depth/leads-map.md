# Leads map

The leads on a map, so a team can plan calls and visits by area.

**State:** in progress, not finished. The map is in the desktop and web apps (`apps/crm/src/LeadsMap.jsx`, `PropertyMap.jsx`), on
OpenStreetMap's tiles. On the server, `crm-places` finds where each property is from free US Census data (built, to review).
Reverse lookups and "leads near here" (`scaffolds/leads-map`) are a scaffold.

## In pictures

### How a lead gets on the map

```mermaid
flowchart TB
    L["A lead"] --> A{"Has its own<br/>coordinates?"}
    A -->|"Yes"| P["✅ Placed exactly"]
    A -->|"No"| B{"Address found by<br/>the server?"}
    B -->|"Found"| P
    B -->|"Not found,<br/>or not yet"| Q{"A ZIP code?"}
    Q -->|"Yes"| Z["ZIP code centre,<br/>marked approximate"]
    Q -->|"No"| N["Counted as without<br/>a location"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class Z wait
    class N stop
    class A,B,Q ask
```

### What it does, and not yet

```mermaid
mindmap
  root((Leads map))
    Does
      A pin for every lead
      The list of what is in view
      Pins grouped when zoomed out
      Do-not-call marked
      Exact places found on the server
    Not yet
      Leads near here
      Draw an area, make a call list
```

## What a person does

- Open the map, like a property search map: a pin for every lead they may see, and beside it a list of what is in view. Moving
  the map changes the list.
- Zoomed out, nearby pins are grouped into a count. Do-not-call leads are marked.
- Point at a card to light its pin; pick a pin to bring its card forward: owner, address, stage.
- On a lead's own page, see where its property is.

A lead is placed from its own coordinates, or by the server from its address: at once at its ZIP code's centre, marked
"approximate", then at its exact place from the US Census Bureau's free geocoder. Only the street, city, state and ZIP are sent.
Each property is looked up once, again if its address changes.

## What it does not do yet

- **"Leads near here"** search: planned (scaffold).
- **Drawing an area** and turning it into a call list: planned.

## In the older Lists desktop app

The Lists app (`apps/lists-desktop`) shows areas a list covers, property pictures, and the FEMA flood zone of a property when its
coordinates are known. Only the coordinates are sent to FEMA.
