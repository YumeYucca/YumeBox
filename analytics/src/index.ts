import { zValidator } from "@hono/zod-validator";
import { Hono } from "hono";
import { bodyLimit } from "hono/body-limit";
import { z } from "zod";
import type { Bindings } from "./env";
import { analyticsEventSchema } from "./events";
import { isDistributionDimension, queryDistribution } from "./lib/analytics";
import { hashDeviceId, tokensEqual } from "./lib/crypto";
import { upsertDevice } from "./lib/devices";
import { distributionValues, loadOverview, loadPublicMetrics, loadTrend } from "./lib/metrics";

const daysSchema = z.coerce.number().int().min(1).max(90);

function parseDays(value: string | undefined): number | null {
  const result = daysSchema.safeParse(value ?? "30");
  return result.success ? result.data : null;
}

export function createApp() {
  const app = new Hono<{ Bindings: Bindings }>();

  app.get("/healthz", (c) => c.json({ status: "ok", service: "yumebox-analytics" }));

  app.post(
    "/api/v1/events",
    bodyLimit({
      maxSize: 8 * 1024,
      onError: (c) => c.json({ error: "payload_too_large" }, 413),
    }),
    zValidator("json", analyticsEventSchema, (result, c) => {
      if (!result.success) return c.json({ error: "invalid_payload" }, 400);
    }),
    async (c) => {
      const secret = c.env.DEVICE_HASH_SECRET?.trim();
      if (!secret) return c.json({ error: "ingest_not_configured" }, 503);

      const event = c.req.valid("json");
      const deviceHash = await hashDeviceId(event.deviceId, secret);
      const nowSeconds = Math.floor(Date.now() / 1000);

      c.env.ANALYTICS.writeDataPoint({
        blobs: [
          "1",
          deviceHash,
          event.appVersion,
          String(event.versionCode),
          event.androidVersion,
          event.manufacturer ?? "Unknown",
        ],
        doubles: [1],
        indexes: [deviceHash],
      });

      c.executionCtx.waitUntil(
        upsertDevice(c.env.DB, event, deviceHash, nowSeconds).catch((error: unknown) => {
          console.error("Failed to update the device registry", error);
        }),
      );

      return c.json({ accepted: true }, 202);
    },
  );

  app.use("/api/v1/stats/*", async (c, next) => {
    c.header("Cache-Control", "no-store");
    const expected = c.env.STATS_API_TOKEN?.trim();
    if (!expected) return c.json({ error: "stats_not_configured" }, 503);
    const authorization = c.req.header("Authorization") ?? "";
    const received = authorization.startsWith("Bearer ") ? authorization.slice(7) : "";
    if (!received || !(await tokensEqual(received, expected))) {
      c.header("WWW-Authenticate", "Bearer");
      return c.json({ error: "unauthorized" }, 401);
    }
    await next();
  });

  app.get("/api/v1/stats/overview", async (c) => {
    return c.json(await loadOverview(c.env));
  });

  app.get("/api/v1/stats/trend", async (c) => {
    const days = parseDays(c.req.query("days"));
    if (!days) return c.json({ error: "days_must_be_between_1_and_90" }, 400);

    return c.json({
      days,
      trend: await loadTrend(c.env, days),
    });
  });

  app.get("/api/v1/stats/distribution/:dimension", async (c) => {
    const dimension = c.req.param("dimension");
    const days = parseDays(c.req.query("days"));
    if (!isDistributionDimension(dimension)) return c.json({ error: "unknown_dimension" }, 404);
    if (!days) return c.json({ error: "days_must_be_between_1_and_90" }, 400);

    const rows = await queryDistribution(c.env, dimension, days);
    return c.json({
      dimension,
      days,
      values: distributionValues(rows),
    });
  });

  app.get("/api/v1/public/metrics", async (c) => {
    const days = parseDays(c.req.query("days"));
    if (!days) return c.json({ error: "days_must_be_between_1_and_90" }, 400);

    const metrics = await loadPublicMetrics(c.env, days);
    c.header("Cache-Control", "public, max-age=60");
    return c.json(metrics);
  });

  app.notFound((c) => c.json({ error: "not_found" }, 404));
  app.onError((error, c) => {
    if (c.req.path.startsWith("/api/v1/stats/") || c.req.path === "/api/v1/public/metrics") {
      console.error("Stats query failed", error);
      return c.json({ error: "stats_query_failed" }, 502);
    }
    console.error("Unhandled request failure", error);
    return c.json({ error: "internal_error" }, 500);
  });

  return app;
}

const app = createApp();

export default {
  async fetch(request, env, ctx): Promise<Response> {
    const path = new URL(request.url).pathname;
    if (path === "/healthz" || path.startsWith("/api/")) {
      return app.fetch(request, env, ctx);
    }
    return env.ASSETS.fetch(request);
  },
} satisfies ExportedHandler<Bindings>;
