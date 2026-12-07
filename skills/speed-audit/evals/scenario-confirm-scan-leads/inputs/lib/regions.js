import { db } from "./db";

const REGIONS = ["europe", "asia", "americas"];

export async function regionCounts() {
  const counts = {};
  for (const region of REGIONS) {
    counts[region] = await db.trip.count({ where: { region } });
  }
  return counts;
}
