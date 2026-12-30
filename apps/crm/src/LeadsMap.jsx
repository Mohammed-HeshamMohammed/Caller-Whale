import { useEffect, useMemo, useRef, useState } from "react";
import "leaflet/dist/leaflet.css";
import { Crosshair, MapPin } from "@phosphor-icons/react";
import { useCrm } from "./context.jsx";
import { locateLabel, useLeadPlaces } from "./useLeadPlaces.js";
import { UNGROUP_AT, groupLeads, oneSpot, viewAsk } from "./leadsMap.ts";
import { usePage } from "./usePage.js";
import { leadFromServer } from "./remote/translate.ts";
import { Badge, Button, Checkbox, Status, money, propertyFacts, useShowMore, count } from "./ui.jsx";

// The leads map, in the manner of a property search map: a pin for every lead with its price, nearby pins grouped
// into a count when zoomed out, and the list beside it showing what is in view. Pointing at a card lights its pin;
// choosing a pin brings its card forward. Leads are placed from their own coordinates, their address (looked up once,
// when asked) or, at once and approximately, their ZIP code's centre.

const LISTED = 50; // leads of the view listed at a time
const MOST_LISTED = 500; // the most the server lists
const NONE = [];

const short = value => {
  if (!(value > 0)) return "";
  if (value >= 1e6) return "$" + (value / 1e6).toFixed(value >= 1e7 ? 0 : 1).replace(/\.0$/, "") + "M";
  if (value >= 1e3) return "$" + Math.round(value / 1e3) + "K";
  return "$" + Math.round(value);
};
const pinLabel = lead => short(lead.value) || (lead.beds != null ? lead.beds + " bd" : "");
function leadPopup(lead, open) {
  const box = document.createElement("div");
  box.className = "map-popup";
  const line = (tag, text, className) => {
    if (!text) return;
    const element = document.createElement(tag);
    element.textContent = text;
    if (className) element.className = className;
    box.append(element);
  };
  line("strong", lead.value > 0 ? money(lead.value) : lead.address, "map-popup-title");
  if (lead.value > 0) line("span", lead.address);
  line("small", [lead.city, lead.region, lead.zip].filter(Boolean).join(", "));
  line("span", propertyFacts(lead).join(" · "), "map-popup-facts");
  line("span", lead.name, "map-popup-owner");
  line("small", [lead.stage, lead.phone, lead.geo?.precision === "zip" ? "ZIP area · approximate" : ""].filter(Boolean).join(" · "));
  const button = document.createElement("button");
  button.type = "button";
  button.className = "button primary";
  button.textContent = "Open lead";
  button.addEventListener("click", open);
  box.append(button);
  return box;
}

const placeOf = lead => (lead.geo && Number.isFinite(lead.geo.lat) && Number.isFinite(lead.geo.lng) ? lead.geo : null);

/**
 * What the server has for the map, when this device holds only some of the leads: `ask` is the page's search (null: everything is here).
 * null while it is not asked, or cannot answer. The last view stays drawn while the next one is on its way.
 */
function useServerMap(ask, view, spot, rows) {
  const { state } = useCrm();
  const { answer: counts, waiting } = usePage("leads/map", ask);
  const { answer: seen } = usePage("leads/map", ask && counts && view ? { ...ask, ...viewAsk(view.box, view.zoom), rows } : null);
  const [[south, west], [north, east]] = spot?.box || [[], []];
  const { answer: there } = usePage("leads/map", ask && counts && spot ? { ...ask, zoom: 22, south, west, north, east, rows } : null);
  const search = JSON.stringify(ask);
  const [last, setLast] = useState({ search: "", seen: null });
  if (seen && (seen !== last.seen || search !== last.search)) setLast({ search, seen });
  const shown = seen || (last.search === search ? last.seen : null);
  const listed = spot ? there : shown;
  return useMemo(() => {
    if (!ask || (!counts && !waiting)) return null;
    const held = new Map(state.leads.map(lead => [lead.id, lead]));
    const pins = (shown?.pins || []).map(pin => { const placed = leadFromServer(pin); return { ...(held.get(pin.id) || placed), geo: placed.geo }; }).filter(placeOf);
    return {
      counts: counts || { total: 0, placed: 0, exact: 0 },
      waiting: !counts || !shown,
      groups: [...(shown?.groups || []).map(group => ({ ...group, key: group.lat + "," + group.lng })),
        ...pins.map(lead => ({ key: lead.id, lat: lead.geo.lat, lng: lead.geo.lng, n: 1, exact: lead.geo.precision === "address", box: [[lead.geo.lat, lead.geo.lng], [lead.geo.lat, lead.geo.lng]], lead }))],
      pins,
      listed: (listed?.listed || []).map(id => held.get(id)).filter(Boolean),
      total: listed?.total || 0,
    };
  // eslint-disable-next-line react-hooks/exhaustive-deps -- search stands for ask
  }, [search, counts, waiting, shown, listed, state.leads]);
}

/** `total` is how many leads the workspace (or list) has when this device holds only some of them, and `ask` how the server finds them. */
export function LeadsMap({ leads: held, total = 0, ask = null }) {
  const { state, navigate } = useCrm();
  const host = useRef(null);
  const mapRef = useRef(null);
  const leafletRef = useRef(null);
  const layerRef = useRef(null);
  const pinsRef = useRef(new Map());
  // The lead whose card is open on the map. Pins are redrawn whenever the map moves (opening a card near the edge
  // moves it), so the open card is opened again on its new pin.
  const openRef = useRef(null);
  const redrawing = useRef(false);
  const cardsRef = useRef(new Map());
  const [view, setView] = useState(null); // the map's zoom, and its bounds as box: [[south, west], [north, east]]
  const [rows, setRows] = useState(LISTED);
  const [onlyInView, setOnlyInView] = useState(true);
  const [hovered, setHovered] = useState(null);
  const [selected, setSelected] = useState(null);
  // Leads sharing one spot (a ZIP centre, or one building): chosen from their bubble, they are what the list shows.
  const [spot, setSpot] = useState(null);
  const [mapState, setMapState] = useState("Loading map");
  const server = useServerMap(ask, view, spot, rows);
  const leads = server ? NONE : held; // the server has every lead, and finds their places itself
  const places = useLeadPlaces(leads, { auto: true });
  const { engine, locating, locate, notFound, toLocate } = places;
  const placed = useMemo(() => leads.filter(placeOf), [leads]);
  const counts = server ? server.counts : { total: leads.length, placed: placed.length, exact: places.exact };
  const unplaced = counts.total - counts.placed;
  const box = server?.counts.box;
  useEffect(() => setSpot(null), [counts.exact]);
  useEffect(() => setRows(LISTED), [view, spot]);

  // The map itself, once.
  useEffect(() => {
    if (!state.online || !host.current) return undefined;
    let map, observer,
      disposed = false;
    const pins = pinsRef.current;
    import("leaflet")
      .then(L => {
        if (disposed) return;
        leafletRef.current = L;
        const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
        map = L.map(host.current, { zoomControl: true, zoomAnimation: !reduce, fadeAnimation: !reduce, markerZoomAnimation: !reduce }).setView(
          [39.5, -98.35],
          4,
        );
        mapRef.current = map;
        L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
          maxZoom: 19,
          attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
        })
          .on("tileerror", () => !disposed && setMapState("Map tiles unavailable · the list still works"))
          .on("tileload", () => !disposed && setMapState("Ready"))
          .addTo(map);
        layerRef.current = L.layerGroup().addTo(map);
        const report = () => {
          const bounds = map.getBounds();
          setView({ zoom: map.getZoom(), box: [
            [bounds.getSouth(), bounds.getWest()],
            [bounds.getNorth(), bounds.getEast()],
          ] });
        };
        map.on("moveend zoomend", report);
        observer = new ResizeObserver(() => {
          if (!disposed && mapRef.current === map && map.getPane("mapPane")) map.invalidateSize({ animate: false });
        });
        observer.observe(host.current);
        report();
      })
      .catch(() => !disposed && setMapState("The map could not load · the list still works"));
    return () => {
      disposed = true;
      observer?.disconnect();
      map?.remove();
      mapRef.current = null;
      layerRef.current = null;
      pins.clear();
    };
  }, [state.online]);

  // Frame every lead once the first places are known.
  const framed = useRef(false);
  useEffect(() => {
    const map = mapRef.current,
      L = leafletRef.current;
    if (!map || !L || framed.current || !(box || placed.length)) return;
    framed.current = true;
    map.fitBounds(L.latLngBounds(box || placed.map(lead => [lead.geo.lat, lead.geo.lng])).pad(0.1), { maxZoom: 15, animate: false });
  }, [placed, box, mapState]);

  const groups = useMemo(() => {
    if (server) return server.groups;
    if (!view) return NONE;
    const [[south, west], [north, east]] = view.box, y = (north - south) / 4, x = (east - west) / 4; // a little beyond the edges, for short moves
    return groupLeads(placed.filter(({ geo }) => geo.lat >= south - y && geo.lat <= north + y && geo.lng >= west - x && geo.lng <= east + x), view.zoom);
  }, [server, placed, view]);

  // Pins for what is in view, grouped by distance on screen; redrawn whenever the view or the leads change.
  useEffect(() => {
    const map = mapRef.current,
      L = leafletRef.current,
      layer = layerRef.current;
    if (!map || !L || !layer) return;
    redrawing.current = true;
    layer.clearLayers();
    redrawing.current = false;
    pinsRef.current.clear();
    for (const group of groups) {
      if (!group.lead) {
        const size = group.n >= 1000 ? 56 : group.n >= 100 ? 48 : 40;
        const same = oneSpot(group);
        L.marker([group.lat, group.lng], {
          icon: L.divIcon({
            className: "map-cluster-icon",
            html: `<span class="map-cluster${group.exact ? "" : " is-approximate"}">${group.n.toLocaleString()}</span>`,
            iconSize: [size, size],
          }),
          keyboard: true,
          title: group.n.toLocaleString() + (group.n === 1 ? " lead" : " leads") + (same ? " at this spot · show them" : " here · zoom in"),
        })
          .on("click", () => {
            // Leads on one spot never separate by zooming: list them instead.
            if (same) setSpot({ ids: group.ids, box: group.box, approximate: !group.exact, count: group.n });
            else map.fitBounds(L.latLngBounds(group.box).pad(0.2), { maxZoom: UNGROUP_AT });
          })
          .addTo(layer);
        continue;
      }
      const { lead } = group;
      const label = pinLabel(lead);
      const pin = document.createElement("span");
      pin.className =
        "map-pin" + (label ? "" : " is-dot") + (lead.geo.precision === "zip" ? " is-approximate" : "") + (lead.verdict === "Do not call" ? " is-blocked" : "");
      pin.textContent = label;
      const marker = L.marker([lead.geo.lat, lead.geo.lng], {
        icon: L.divIcon({ className: "map-pin-icon", html: pin, iconSize: null }),
        keyboard: true,
        title: lead.name + " · " + lead.address,
        riseOnHover: true,
      })
        .bindPopup(() => leadPopup(lead, () => navigate("work/leads/" + lead.id)), { closeButton: true, autoPanPadding: [24, 24], maxWidth: 280 })
        .on("click", () => {
          // The lead's card comes forward in the list too: leave a spot list it is not part of.
          setSpot(current => (current && !current.ids?.has(lead.id) ? null : current));
          setSelected(lead.id);
        })
        .on("mouseover", () => setHovered(lead.id))
        .on("mouseout", () => setHovered(current => (current === lead.id ? null : current)))
        .on("popupopen", () => (openRef.current = lead.id))
        .on("popupclose", () => !redrawing.current && openRef.current === lead.id && (openRef.current = null))
        .addTo(layer);
      pinsRef.current.set(lead.id, marker);
    }
    const open = openRef.current && pinsRef.current.get(openRef.current);
    if (open) {
      // Opened again where it already fits: no second move of the map.
      open.getPopup().options.autoPan = false;
      open.openPopup();
      open.getPopup().options.autoPan = true;
    }
  }, [groups, navigate]);

  // A lead pointed at or chosen in either place lights up in both.
  useEffect(() => {
    for (const [id, marker] of pinsRef.current) {
      const element = marker.getElement()?.querySelector(".map-pin");
      element?.classList.toggle("is-hot", id === hovered || id === selected);
      if (id === hovered || id === selected) marker.setZIndexOffset(1000);
      else marker.setZIndexOffset(0);
    }
  }, [hovered, selected, groups]);
  useEffect(() => {
    const card = selected && cardsRef.current.get(selected);
    const list = card?.parentElement;
    if (!card || !list) return;
    const top = card.offsetTop - list.offsetTop;
    if (top < list.scrollTop || top + card.offsetHeight > list.scrollTop + list.clientHeight)
      list.scrollTo({ top: Math.max(0, top - 8), behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth" });
  }, [selected]);

  function focusLead(lead) {
    setSelected(lead.id);
    const place = placeOf(lead);
    if (place && mapRef.current) mapRef.current.setView([place.lat, place.lng], Math.max(mapRef.current.getZoom(), UNGROUP_AT), { animate: true });
  }

  const listed = useMemo(() => {
    let found;
    if (server) {
      const picked = !spot && (server.listed.find(lead => lead.id === selected) || server.pins.find(lead => lead.id === selected));
      return picked ? [picked, ...server.listed.filter(lead => lead !== picked)] : server.listed;
    }
    if (spot) found = leads.filter(lead => spot.ids.has(lead.id));
    else if (!onlyInView || !view) found = leads;
    else {
      const [[south, west], [north, east]] = view.box;
      found = placed.filter(lead => lead.geo.lat >= south && lead.geo.lat <= north && lead.geo.lng >= west && lead.geo.lng <= east);
    }
    // The lead picked on the map leads the list, so its card is always on screen.
    const picked = selected && found.findIndex(lead => lead.id === selected);
    return picked > 0 ? [found[picked], ...found.slice(0, picked), ...found.slice(picked + 1)] : found;
  }, [leads, placed, view, onlyInView, spot, selected, server]);
  const [first, showMore] = useShowMore(listed, LISTED);
  const cards = server ? listed : first;
  const rest = server ? server.total - server.listed.length : 0;
  const more = !server ? showMore : rest > 0 && (
    <div className="show-more">
      <span>Showing {server.listed.length.toLocaleString()} of {server.total.toLocaleString()}{rows >= MOST_LISTED && !spot ? " · zoom in for the rest" : ""}</span>
      {rows < MOST_LISTED && <Button onClick={() => setRows(rows + LISTED)}>Show {Math.min(LISTED, rest)} more</Button>}
    </div>
  );

  return (
    <section className="leads-map view-in" aria-label="Leads map">
      <div className="leads-map-bar">
        <div className="leads-map-counts" role="status">
          {server?.waiting && !counts.total ? "Counting your leads…" : <><strong>{counts.placed.toLocaleString()}</strong> of {counts.total.toLocaleString()} leads on the map</>}
          {!server && total > leads.length && <span> · the first {leads.length.toLocaleString()} of {count(total)} are loaded</span>}
          {counts.exact > 0 && <span> · {counts.exact.toLocaleString()} at their address</span>}
          {counts.placed - counts.exact > 0 && <span> · {(counts.placed - counts.exact).toLocaleString()} in their ZIP area</span>}
          {notFound > 0 && <span> · {notFound.toLocaleString()} addresses not found</span>}
          {unplaced > 0 && <span> · {unplaced.toLocaleString()} without a location</span>}
        </div>
        <div className="row">
          {!server && <Checkbox label="List what's on the map" checked={onlyInView} onChange={event => setOnlyInView(event.target.checked)} />}
          {engine && toLocate.length > 0 && (
            <Button variant="primary" icon={Crosshair} disabled={Boolean(locating)} onClick={locate}>
              {locateLabel(places)}
            </Button>
          )}
        </div>
      </div>
      {engine === false && !server && (
        <p className="notice subtle">Placing leads by their address needs Caller Whale's engine (the desktop app). Leads with coordinates are shown.</p>
      )}
      <div className="leads-map-layout">
        <div className="leads-map-surface">
          {state.online ? (
            <div ref={host} className="leads-map-canvas" aria-label="Map of leads" />
          ) : (
            <div className="property-map-offline">
              <MapPin size={32} />
              <strong>The map needs a connection</strong>
              <p>The list beside it still works.</p>
            </div>
          )}
          {state.online && mapState !== "Ready" && <div className="property-map-status">{mapState}</div>}
        </div>
        <div className="leads-map-list" aria-label="Leads in view">
          {spot ? (
            <div className="leads-map-spot" role="status">
              <span>
                <strong>{spot.count.toLocaleString()} leads at one spot</strong>
                {spot.approximate && <small>Their ZIP code's centre: only the ZIP is known so far.</small>}
              </span>
              <Button onClick={() => setSpot(null)}>Show all in view</Button>
            </div>
          ) : (
            <p className="muted leads-map-list-count">
              {server?.waiting && !server.total ? "Counting this area…" : `${(server ? server.total : listed.length).toLocaleString()} ${server || onlyInView ? "in this area" : "leads"}`}
            </p>
          )}
          {!listed.length && !server?.waiting && <p className="muted">No leads in this part of the map. Zoom out or move the map.</p>}
          {cards.map(lead => (
            <article
              key={lead.id}
              ref={element => (element ? cardsRef.current.set(lead.id, element) : cardsRef.current.delete(lead.id))}
              className={"map-card" + (lead.id === selected ? " is-selected" : "") + (lead.id === hovered ? " is-hot" : "")}
              onMouseEnter={() => setHovered(lead.id)}
              onMouseLeave={() => setHovered(current => (current === lead.id ? null : current))}
            >
              <button type="button" className="map-card-main" onClick={() => focusLead(lead)}>
                {/* The price leads, as on a property search; a list without prices leads with the address. */}
                {lead.value > 0 ? (
                  <>
                    <span className="map-card-price">{money(lead.value)}</span>
                    <span className="map-card-facts">{propertyFacts(lead).join(" · ")}</span>
                    <span className="map-card-address">{lead.address}</span>
                  </>
                ) : (
                  <>
                    <span className="map-card-price is-address">{lead.address}</span>
                    <span className="map-card-facts">{propertyFacts(lead).join(" · ")}</span>
                  </>
                )}
                <small>{[lead.city, lead.region, lead.zip].filter(Boolean).join(", ")}</small>
                <small className="map-card-owner">{lead.name}</small>
              </button>
              <div className="map-card-foot">
                <Status value={lead.stage} />
                {lead.geo?.precision === "zip" && <Badge>ZIP area</Badge>}
                {!placeOf(lead) && <Badge>Not on the map</Badge>}
                <Button onClick={() => navigate("work/leads/" + lead.id)}>Open</Button>
              </div>
            </article>
          ))}
          {more}
        </div>
      </div>
      <p className="property-map-note muted">
        Leads appear at once on their ZIP code's centre; their exact places then come from the US Census Bureau, found automatically as the map opens. Only street,
        city, state and ZIP are sent, and each address is looked up once. ZIP-area pins are approximate.
      </p>
    </section>
  );
}
