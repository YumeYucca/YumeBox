import type { Bindings } from "../env";
import type { Distribution, PublicMetrics, TrendPoint } from "../metrics";
import { queryActivityTrend, type ActivityRow, type DistributionRow } from "./analytics";
import { mergeDeviceVersions, prepareDeviceDistribution } from "./devices";

type OverviewRow = Omit<PublicMetrics["overview"], "generatedAt">;
type NewDeviceRow = Pick<TrendPoint, "date" | "newDevices">;

function prepareOverview(db: D1Database, now: Date) {
  const todayStart = Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()) / 1000;
  const weekStart = Math.floor(now.getTime() / 1000) - 7 * 86_400;
  return db.prepare(
    `SELECT
      COUNT(*) AS totalDevices,
      COALESCE(SUM(launch_count), 0) AS totalLaunches,
      COALESCE(SUM(CASE WHEN last_seen_at >= ?1 THEN 1 ELSE 0 END), 0) AS activeToday,
      COALESCE(SUM(CASE WHEN last_seen_at >= ?2 THEN 1 ELSE 0 END), 0) AS activeThisWeek,
      COALESCE(SUM(CASE WHEN first_seen_at >= ?1 THEN 1 ELSE 0 END), 0) AS newToday
    FROM devices`,
  ).bind(todayStart, weekStart);
}

function overviewValues(now: Date, row: OverviewRow | null): PublicMetrics["overview"] {
  return {
    generatedAt: now.toISOString(),
    totalDevices: Number(row?.totalDevices ?? 0),
    totalLaunches: Number(row?.totalLaunches ?? 0),
    activeToday: Number(row?.activeToday ?? 0),
    activeThisWeek: Number(row?.activeThisWeek ?? 0),
    newToday: Number(row?.newToday ?? 0),
  };
}

export async function loadOverview(env: Bindings) {
  const now = new Date();
  return overviewValues(now, await prepareOverview(env.DB, now).first<OverviewRow>());
}

function prepareRegistrations(db: D1Database, since: number) {
  return db.prepare(
    `SELECT date(first_seen_at, 'unixepoch') AS date, COUNT(*) AS newDevices
      FROM devices
      WHERE first_seen_at >= ?1
      GROUP BY date
      ORDER BY date`,
  ).bind(since);
}

function mergeTrend(activity: ActivityRow[], registrations: NewDeviceRow[]): TrendPoint[] {
  const trend = new Map<string, TrendPoint>();
  for (const row of activity) {
    trend.set(row.date, {
      date: row.date,
      launches: Number(row.launches),
      activeDevices: Number(row.activeDevices),
      newDevices: 0,
    });
  }
  for (const row of registrations) {
    const current = trend.get(row.date) ?? {
      date: row.date,
      launches: 0,
      activeDevices: 0,
      newDevices: 0,
    };
    current.newDevices = Number(row.newDevices);
    trend.set(row.date, current);
  }
  return [...trend.values()].sort((left, right) => left.date.localeCompare(right.date));
}

export async function loadTrend(env: Bindings, days: number) {
  const since = Math.floor(Date.now() / 1000) - days * 86_400;
  const [activity, registrations] = await Promise.all([
    queryActivityTrend(env, days),
    prepareRegistrations(env.DB, since).all<NewDeviceRow>(),
  ]);
  return mergeTrend(activity, registrations.results);
}

export function distributionValues(rows: DistributionRow[]): Distribution[] {
  return rows.map((row) => ({
    value: row.value,
    devices: Number(row.devices),
    launches: Number(row.launches),
  }));
}

// D1 returns results in statement order, but its generic only describes homogeneous batches.
async function loadDeviceMetrics(db: D1Database, now: Date, since: number) {
  const batch = await db.batch([
    prepareOverview(db, now),
    prepareRegistrations(db, since),
    prepareDeviceDistribution(db, "appVersion", since),
    prepareDeviceDistribution(db, "androidVersion", since),
    prepareDeviceDistribution(db, "manufacturer", since),
  ]) as [
    D1Result<OverviewRow>,
    D1Result<NewDeviceRow>,
    D1Result<Distribution>,
    D1Result<Distribution>,
    D1Result<Distribution>,
  ];
  if (batch.some((result) => !result.success)) throw new Error("Device metrics query failed");
  return batch;
}

export async function loadPublicMetrics(env: Bindings, days: number): Promise<PublicMetrics> {
  const now = new Date();
  const since = Math.floor(now.getTime() / 1000) - days * 86_400;
  const [[overview, registrations, versions, androidVersion, manufacturer], activity] = await Promise.all([
    loadDeviceMetrics(env.DB, now, since),
    queryActivityTrend(env, days),
  ]);
  return {
    generatedAt: new Date().toISOString(),
    days,
    overview: overviewValues(now, overview.results[0] ?? null),
    trend: mergeTrend(activity, registrations.results),
    distributions: {
      versions: mergeDeviceVersions(versions.results).map((row) => ({
        version: row.value,
        versionCode: "",
        devices: row.devices,
        launches: row.launches,
      })),
      androidVersion: distributionValues(androidVersion.results),
      manufacturer: distributionValues(manufacturer.results),
    },
  };
}
