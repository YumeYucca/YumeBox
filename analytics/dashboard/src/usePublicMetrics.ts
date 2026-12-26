import { useEffect, useState } from "react";
import type { PublicMetrics } from "../../src/metrics";

const REFRESH_MS = 60_000;

export function usePublicMetrics(days: number) {
  const [data, setData] = useState<PublicMetrics | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    let timer: number | undefined;
    let loading = false;
    let nextRefresh = 0;

    function schedule() {
      window.clearTimeout(timer);
      if (signal.aborted || document.hidden || loading) return;
      const remaining = nextRefresh - Date.now();
      if (remaining > 0) timer = window.setTimeout(schedule, remaining);
      else void load();
    }

    async function load() {
      loading = true;
      try {
        const response = await fetch(`/api/v1/public/metrics?days=${Math.max(days, 14)}`, { signal });
        if (!response.ok) throw new Error("统计服务暂时不可用");
        const next = (await response.json()) as PublicMetrics;
        if (signal.aborted) return;
        setData(next);
        setError("");
      } catch (reason) {
        if (!signal.aborted) setError(reason instanceof Error ? reason.message : "加载失败");
      } finally {
        loading = false;
        nextRefresh = Date.now() + REFRESH_MS;
        schedule();
      }
    }

    document.addEventListener("visibilitychange", schedule);
    schedule();
    return () => {
      document.removeEventListener("visibilitychange", schedule);
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [days]);

  return { data, error };
}
