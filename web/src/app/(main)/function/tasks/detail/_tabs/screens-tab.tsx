"use client";

import * as React from "react";

import { Camera } from "lucide-react";

import { ScreenshotLightbox, type Shot, ShotImage, toolLabel } from "@/components/screenshot-gallery";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { api } from "@/lib/api";
import { setVisibleInterval } from "@/lib/polling";
import type { Activity } from "@/lib/types";

function fmtTime(ts?: string): string {
  if (!ts) return "";
  const d = new Date(ts);
  if (Number.isNaN(d.getTime())) return "";
  return d.toLocaleString(undefined, {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
}

// flatten turns the screenshot activity rows (newest first) into one shot per image.
function flatten(rows: Activity[]): Shot[] {
  const out: Shot[] = [];
  for (const r of rows) {
    for (const path of r.metadata?.screenshots ?? []) {
      out.push({ path, worker: r.worker, ts: r.ts, tool: r.tool, seq: r.seq });
    }
  }
  return out;
}

function ShotCard({ shot, onOpen }: { shot: Shot; onOpen: () => void }) {
  return (
    <button
      type="button"
      onClick={onOpen}
      className="group flex flex-col overflow-hidden rounded-lg border bg-card text-left transition-colors hover:border-primary focus-visible:outline-2 focus-visible:outline-ring"
    >
      <ShotImage path={shot.path} className="aspect-video w-full" />
      <div className="flex min-w-0 items-center gap-2 border-t px-2.5 py-1.5 text-xs">
        <span className="shrink-0 font-medium">{shot.worker}</span>
        <span className="min-w-0 flex-1 truncate text-muted-foreground">{toolLabel(shot.tool)}</span>
        <span className="shrink-0 text-muted-foreground tabular-nums">{fmtTime(shot.ts)}</span>
      </div>
    </button>
  );
}

// ScreensTab is the task's screenshot gallery: what the agents' browsers looked
// like, newest first, with the latest screen of each agent on top.
export function ScreensTab({ taskId }: { taskId: string }) {
  const [rows, setRows] = React.useState<Activity[] | null>(null);
  const [error, setError] = React.useState("");
  const [open, setOpen] = React.useState<number | null>(null);

  const load = React.useCallback(
    () =>
      api
        .taskScreenshots(taskId)
        .then((r) => {
          setRows(r);
          setError("");
        })
        .catch((e) => setError((e as Error).message)),
    [taskId],
  );

  React.useEffect(() => {
    void load();
    return setVisibleInterval(load, 8000);
  }, [load]);

  const shots = React.useMemo(() => flatten(rows ?? []), [rows]);
  // newest shot per agent, for the "latest screens" strip
  const latest = React.useMemo(() => {
    const seen = new Set<string>();
    const out: { shot: Shot; index: number }[] = [];
    shots.forEach((shot, index) => {
      const key = shot.worker ?? "";
      if (seen.has(key)) return;
      seen.add(key);
      out.push({ shot, index });
    });
    return out;
  }, [shots]);

  if (rows === null && !error) {
    return (
      <div className="grid gap-3 p-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {Array.from({ length: 4 }, (_, i) => (
          // biome-ignore lint/suspicious/noArrayIndexKey: static skeleton placeholders
          <Skeleton key={i} className="aspect-video w-full rounded-lg" />
        ))}
      </div>
    );
  }

  if (error && rows === null) {
    return <p className="p-4 text-destructive text-sm">Couldn't load screenshots: {error}</p>;
  }

  if (shots.length === 0) {
    return (
      <Empty className="m-4 border">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <Camera />
          </EmptyMedia>
          <EmptyTitle>No screenshots yet</EmptyTitle>
          <EmptyDescription>
            Screens show up here when an agent takes a screenshot with the browser MCP. Enable the "browser" server
            under System › MCP and give it to an agent to use it.
          </EmptyDescription>
        </EmptyHeader>
      </Empty>
    );
  }

  return (
    <div className="flex flex-col gap-4 p-4">
      <Card size="sm">
        <CardHeader>
          <CardTitle>Latest screen per agent</CardTitle>
          <CardDescription>Refreshes every few seconds while you have this tab open.</CardDescription>
        </CardHeader>
        <CardContent className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {latest.map(({ shot, index }) => (
            <ShotCard key={shot.path} shot={shot} onOpen={() => setOpen(index)} />
          ))}
        </CardContent>
      </Card>

      <section className="flex flex-col gap-2">
        <h3 className="font-medium text-sm">
          All screenshots <span className="font-normal text-muted-foreground">· {shots.length}</span>
        </h3>
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {shots.map((shot, index) => (
            <ShotCard key={`${shot.seq}-${shot.path}`} shot={shot} onOpen={() => setOpen(index)} />
          ))}
        </div>
      </section>

      <ScreenshotLightbox shots={shots} index={open} onIndexChange={setOpen} />
    </div>
  );
}
