"use client";

import * as React from "react";

import { ChevronLeft, ChevronRight, ExternalLink, ImageOff } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { mediaUrl } from "@/lib/api";

// One screenshot an agent took, with enough context to caption it.
export interface Shot {
  path: string;
  worker?: string;
  ts?: string;
  tool?: string;
  seq?: number;
}

export function shotName(path: string): string {
  const i = Math.max(path.lastIndexOf("/"), path.lastIndexOf("\\"));
  return i >= 0 ? path.slice(i + 1) : path;
}

// toolLabel turns "mcp__browser__browser_take_screenshot" into "browser_take_screenshot".
export function toolLabel(tool?: string): string {
  if (!tool) return "";
  const parts = tool.split("__");
  return parts[parts.length - 1] || tool;
}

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

// ShotImage is an <img> with a quiet fallback: a screenshot saved outside the work
// dir (or since deleted) can't be served, and a broken-image icon would be noise.
export function ShotImage({ path, className, alt }: { path: string; className?: string; alt?: string }) {
  const [failed, setFailed] = React.useState(false);
  if (failed) {
    return (
      <div
        className={`flex flex-col items-center justify-center gap-1 bg-muted text-[10px] text-muted-foreground ${className ?? ""}`}
        title={`${path} is not readable from the workspace`}
      >
        <ImageOff className="size-4" aria-hidden />
        <span>Not available</span>
      </div>
    );
  }
  return (
    // biome-ignore lint/performance/noImgElement: workspace images are served by the Go backend, not the Next image optimizer.
    <img
      src={mediaUrl(path)}
      alt={alt ?? shotName(path)}
      loading="lazy"
      decoding="async"
      onError={() => setFailed(true)}
      className={`bg-muted object-cover object-top ${className ?? ""}`}
    />
  );
}

// ScreenshotThumbs is the inline strip under a tool call that produced screenshots.
export function ScreenshotThumbs({ shots, className }: { shots: Shot[]; className?: string }) {
  const [open, setOpen] = React.useState<number | null>(null);
  if (shots.length === 0) return null;
  return (
    <div className={`flex flex-wrap gap-2 ${className ?? ""}`}>
      {shots.map((s, i) => (
        <button
          key={s.path}
          type="button"
          onClick={() => setOpen(i)}
          aria-label={`Open screenshot ${shotName(s.path)}`}
          className="overflow-hidden rounded-md border transition-colors hover:border-primary focus-visible:outline-2 focus-visible:outline-ring"
        >
          <ShotImage path={s.path} className="h-24 w-40" />
        </button>
      ))}
      <ScreenshotLightbox shots={shots} index={open} onIndexChange={setOpen} />
    </div>
  );
}

// ScreenshotLightbox shows one screenshot large, with previous/next (buttons and
// arrow keys) across the list it was opened from.
export function ScreenshotLightbox({
  shots,
  index,
  onIndexChange,
}: {
  shots: Shot[];
  index: number | null;
  onIndexChange: (i: number | null) => void;
}) {
  const shot = index !== null ? shots[index] : undefined;
  const hasPrev = index !== null && index > 0;
  const hasNext = index !== null && index < shots.length - 1;

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (index === null) return;
    if (e.key === "ArrowLeft" && hasPrev) {
      e.preventDefault();
      onIndexChange(index - 1);
    } else if (e.key === "ArrowRight" && hasNext) {
      e.preventDefault();
      onIndexChange(index + 1);
    }
  };

  return (
    <Dialog open={shot !== undefined} onOpenChange={(o) => !o && onIndexChange(null)}>
      <DialogContent className="w-[min(96vw,1200px)] max-w-none sm:max-w-none" onKeyDown={onKeyDown}>
        {shot && (
          <>
            <div className="flex min-w-0 items-baseline gap-2 pr-8">
              <DialogTitle className="truncate text-sm">{shotName(shot.path)}</DialogTitle>
              <DialogDescription className="truncate text-xs">
                {[shot.worker, toolLabel(shot.tool), fmtTime(shot.ts)].filter(Boolean).join(" · ")}
              </DialogDescription>
            </div>
            <div className="flex min-h-0 justify-center overflow-auto rounded-md border bg-muted/40">
              <ShotImage path={shot.path} className="h-auto max-h-[72dvh] w-auto max-w-full object-contain" />
            </div>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={!hasPrev}
                onClick={() => index !== null && onIndexChange(index - 1)}
              >
                <ChevronLeft /> Previous
              </Button>
              <Button
                variant="outline"
                size="sm"
                disabled={!hasNext}
                onClick={() => index !== null && onIndexChange(index + 1)}
              >
                Next <ChevronRight />
              </Button>
              <span className="text-muted-foreground text-xs tabular-nums">
                {(index ?? 0) + 1} / {shots.length}
              </span>
              <Button variant="ghost" size="sm" className="ml-auto" asChild>
                <a href={mediaUrl(shot.path)} target="_blank" rel="noreferrer">
                  <ExternalLink /> Open full size
                </a>
              </Button>
            </div>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
