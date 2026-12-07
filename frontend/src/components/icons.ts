import {
  Dumbbell,
  Clock,
  Users,
  Thermometer,
  ShieldCheck,
  Activity,
  Volleyball,
  WavesLadder,
  type LucideIcon,
} from "lucide-react";
import type { FacilityIconName } from "../types";
import {
  Basketball,
  Football,
  PadelRacket,
  Shuttlecock,
  Snooker,
  SquashRacket,
  TableTennis,
  TennisBall,
} from "./sportIcons";

// Ordered: "table tennis" must be checked before "tennis", and snooker before
// swimming so "pool table" never resolves to the swimming pool.
const SPORT_ICON_RULES: Array<[RegExp, LucideIcon]> = [
  [/padel/, PadelRacket],
  [/badminton|shuttle/, Shuttlecock],
  [/squash/, SquashRacket],
  [/table[\s-]?tennis|ping[\s-]?pong/, TableTennis],
  [/tennis/, TennisBall],
  [/basket[\s-]?ball/, Basketball],
  [/futsal|football|soccer/, Football],
  [/volley[\s-]?ball/, Volleyball],
  [/snooker|billiard|pool[\s-]?table/, Snooker],
  [/swim|pool|aquatic/, WavesLadder],
  [/gym|fitness|weight/, Dumbbell],
];

function matchSport(text: string): LucideIcon | null {
  const t = text.toLowerCase();
  for (const [pattern, icon] of SPORT_ICON_RULES) {
    if (pattern.test(t)) return icon;
  }
  return null;
}

/**
 * Picks the sport icon for a facility. The display name is checked first
 * because it is what users see and admins can edit it; the slug may be stale
 * (e.g. the basketball court still lives at "floodlit-futsal-court").
 */
export function getFacilityIcon(facility: { name: string; slug: string }): LucideIcon {
  return matchSport(facility.name) ?? matchSport(facility.slug) ?? Activity;
}

export const FACILITY_ICONS: Record<FacilityIconName, LucideIcon> = {
  grid: PadelRacket,
  feather: Shuttlecock,
  target: SquashRacket,
  circle: TennisBall,
  goal: Basketball,
  disc: TableTennis,
  dumbbell: Dumbbell,
  waves: WavesLadder,
};

export const META_ICONS: Record<string, LucideIcon> = {
  clock: Clock,
  users: Users,
  thermometer: Thermometer,
  shield: ShieldCheck,
};
