import { createLucideIcon } from "lucide-react";

// Sport icons lucide-react does not ship. Drawn on lucide's 24px grid with its
// default 2px round stroke so they sit alongside the stock icons unchanged.

export const Basketball = createLucideIcon("basketball", [
  ["circle", { cx: "12", cy: "12", r: "10", key: "bb-ball" }],
  ["path", { d: "M12 2v20", key: "bb-v" }],
  ["path", { d: "M2 12h20", key: "bb-h" }],
  ["path", { d: "M5.6 4.3C8.2 6.3 9 9 9 12s-.8 5.7-3.4 7.7", key: "bb-l" }],
  ["path", { d: "M18.4 4.3C15.8 6.3 15 9 15 12s.8 5.7 3.4 7.7", key: "bb-r" }],
]);

export const TennisBall = createLucideIcon("tennis-ball", [
  ["circle", { cx: "12", cy: "12", r: "10", key: "tb-ball" }],
  ["path", { d: "M5.5 4.4a9 9 0 0 1 0 15.2", key: "tb-l" }],
  ["path", { d: "M18.5 4.4a9 9 0 0 0 0 15.2", key: "tb-r" }],
]);

export const PadelRacket = createLucideIcon("padel-racket", [
  [
    "path",
    {
      d: "M12 2c3.9 0 6 2.6 6 6.2 0 3.6-2.4 6.3-4.2 7.3V18h-3.6v-2.5C8.4 14.5 6 11.8 6 8.2 6 4.6 8.1 2 12 2z",
      key: "pr-head",
    },
  ],
  ["path", { d: "M10.2 18v3a1 1 0 0 0 1 1h1.6a1 1 0 0 0 1-1v-3", key: "pr-grip" }],
  ["path", { d: "M10 6.5h.01", key: "pr-h1" }],
  ["path", { d: "M14 6.5h.01", key: "pr-h2" }],
  ["path", { d: "M12 9h.01", key: "pr-h3" }],
  ["path", { d: "M10 11.5h.01", key: "pr-h4" }],
  ["path", { d: "M14 11.5h.01", key: "pr-h5" }],
]);

export const SquashRacket = createLucideIcon("squash-racket", [
  ["ellipse", { cx: "10", cy: "8", rx: "5", ry: "6", key: "sr-head" }],
  ["path", { d: "M10 2v12", key: "sr-sv" }],
  ["path", { d: "M5 8h10", key: "sr-sh" }],
  ["path", { d: "M10 14v8", key: "sr-grip" }],
  ["circle", { cx: "18.5", cy: "18.5", r: "2", key: "sr-ball" }],
]);

export const Shuttlecock = createLucideIcon("shuttlecock", [
  ["path", { d: "M9.5 17h5v1.5a2.5 2.5 0 0 1-5 0z", key: "sc-cork" }],
  ["path", { d: "M9.5 17 6 3h12l-3.5 14", key: "sc-skirt" }],
  ["path", { d: "M10.8 17 9.8 3", key: "sc-f1" }],
  ["path", { d: "M13.2 17l1-14", key: "sc-f2" }],
  ["path", { d: "M7.3 8.5h9.4", key: "sc-band" }],
]);

export const TableTennis = createLucideIcon("table-tennis", [
  ["circle", { cx: "10", cy: "10", r: "7", key: "tt-paddle" }],
  ["path", { d: "m15 13 6 6-2 2-6-6", key: "tt-handle" }],
  ["circle", { cx: "19.5", cy: "4.5", r: "2", key: "tt-ball" }],
]);

export const Snooker = createLucideIcon("snooker", [
  ["circle", { cx: "6", cy: "18", r: "2.5", key: "sn-b1" }],
  ["circle", { cx: "11", cy: "18", r: "2.5", key: "sn-b2" }],
  ["circle", { cx: "8.5", cy: "13.7", r: "2.5", key: "sn-b3" }],
  ["path", { d: "M21 3 13.5 10.5", key: "sn-cue" }],
]);

export const Football = createLucideIcon("football", [
  ["circle", { cx: "12", cy: "12", r: "10", key: "fb-ball" }],
  ["path", { d: "M12 7.5l4.3 3.1-1.6 5H9.3l-1.6-5z", key: "fb-patch" }],
  ["path", { d: "M12 7.5V2", key: "fb-s1" }],
  ["path", { d: "m16.3 10.6 5.2-1.6", key: "fb-s2" }],
  ["path", { d: "m14.7 15.6 3.1 4.4", key: "fb-s3" }],
  ["path", { d: "m9.3 15.6-3.1 4.4", key: "fb-s4" }],
  ["path", { d: "M7.7 10.6 2.5 9", key: "fb-s5" }],
]);
