import { describe, it, expect } from "vitest";
import { Activity, Dumbbell, WavesLadder } from "lucide-react";
import { getFacilityIcon } from "../components/icons";
import {
  Basketball,
  Football,
  PadelRacket,
  Shuttlecock,
  Snooker,
  SquashRacket,
  TableTennis,
  TennisBall,
} from "../components/sportIcons";

describe("getFacilityIcon", () => {
  const cases: Array<[string, string, unknown]> = [
    ["Padel Court", "glass-padel-courts", PadelRacket],
    ["Badminton Courts", "badminton-championship-hall", Shuttlecock],
    ["Squash", "glass-back-squash-complex", SquashRacket],
    ["Tennis Courts", "hard-tennis-courts", TennisBall],
    ["Table Tennis", "table-tennis-hall", TableTennis],
    ["Gym", "central-fitness-gym", Dumbbell],
    ["Swimming Pool", "semi-olympic-swimming-pool", WavesLadder],
    ["Snooker", "snooker", Snooker],
    ["Futsal Ground", "futsal", Football],
  ];

  it.each(cases)("%s → expected icon", (name, slug, icon) => {
    expect(getFacilityIcon({ name, slug })).toBe(icon);
  });

  it("prefers the display name over a stale slug", () => {
    expect(getFacilityIcon({ name: "Outdoor BasketBall Court", slug: "floodlit-futsal-court" })).toBe(Basketball);
  });

  it("falls back to the slug, then a generic icon", () => {
    expect(getFacilityIcon({ name: "Court 3", slug: "squash-court-3" })).toBe(SquashRacket);
    expect(getFacilityIcon({ name: "Hall B", slug: "hall-b" })).toBe(Activity);
  });
});
