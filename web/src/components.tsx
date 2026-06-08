import type { CSSProperties, ReactNode } from "react";
import type { BadgeStatus } from "./types";

export interface ChildLike {
  initial: string;
  color: string; // accent color
  soft: string;
  soft2: string;
}

export function Avatar({
  child,
  size = 44,
  ring = false,
}: {
  child: ChildLike;
  size?: number;
  ring?: boolean;
}) {
  const s: CSSProperties = {
    width: size,
    height: size,
    fontSize: size * 0.46,
    background: child.color,
  };
  const av = (
    <span className="avatar" style={s}>
      {child.initial}
    </span>
  );
  if (!ring) return av;
  return (
    <span
      style={{
        padding: 3,
        borderRadius: "50%",
        background: child.soft2,
        display: "inline-flex",
      }}
    >
      {av}
    </span>
  );
}

export function Glyph({
  emoji,
  size = 44,
  radius = 12,
  bg,
  border,
}: {
  emoji: string;
  size?: number;
  radius?: number;
  bg?: string;
  border?: string;
}) {
  return (
    <span
      className="glyph"
      style={{
        width: size,
        height: size,
        fontSize: size * 0.5,
        borderRadius: radius,
        background: bg || "var(--surface-2)",
        borderColor: border || "var(--line)",
      }}
    >
      {emoji}
    </span>
  );
}

/* progress ring with center label */
export function ProgressRing({
  value,
  total,
  size = 128,
  stroke = 13,
  color = "var(--ink)",
}: {
  value: number;
  total: number;
  size?: number;
  stroke?: number;
  color?: string;
}) {
  const r = (size - stroke) / 2;
  const c = 2 * Math.PI * r;
  const pct = total ? value / total : 0;
  const off = c * (1 - pct);
  return (
    <div style={{ position: "relative", width: size, height: size }}>
      <svg width={size} height={size} style={{ transform: "rotate(-90deg)" }}>
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke="var(--line)"
          strokeWidth={stroke}
        />
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke={color}
          strokeWidth={stroke}
          strokeLinecap="round"
          strokeDasharray={c}
          strokeDashoffset={off}
          style={{
            transition: "stroke-dashoffset .6s cubic-bezier(.2,.7,.3,1)",
          }}
        />
      </svg>
      <div
        style={{
          position: "absolute",
          inset: 0,
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          justifyContent: "center",
          lineHeight: 1,
        }}
      >
        <div
          style={{
            fontFamily: "var(--font-display)",
            fontWeight: 600,
            fontSize: size * 0.3,
            color: "var(--ink)",
          }}
        >
          {value}
          <span style={{ color: "var(--muted)", fontSize: size * 0.17 }}>
            /{total}
          </span>
        </div>
        <div
          style={{
            fontSize: size * 0.1,
            fontWeight: 800,
            color: "var(--muted)",
            textTransform: "uppercase",
            letterSpacing: ".06em",
            marginTop: 4,
          }}
        >
          done
        </div>
      </div>
    </div>
  );
}

export interface RowTask {
  title: string;
  emoji: string;
  points: number;
}

/* a single check-off task row in the child view */
export function TaskRow({
  task,
  done,
  onToggle,
}: {
  task: RowTask;
  done: boolean;
  onToggle: () => void;
}) {
  return (
    <button
      onClick={onToggle}
      className="taskrow"
      data-done={done ? "1" : "0"}
      style={{
        width: "100%",
        textAlign: "left",
        display: "flex",
        alignItems: "center",
        gap: 14,
        padding: "14px 16px",
        borderRadius: "var(--r)",
        border: "1px solid var(--line)",
        background: done ? "var(--ok-soft)" : "var(--surface)",
        boxShadow: "var(--sh-sm)",
        transition: "all .18s ease",
      }}
    >
      <Glyph
        emoji={task.emoji}
        size={46}
        radius={14}
        bg={done ? "var(--surface)" : "var(--surface-2)"}
      />
      <div style={{ flex: 1, minWidth: 0 }}>
        <div
          style={{
            fontWeight: 800,
            fontSize: 17,
            color: "var(--ink)",
            textDecoration: done ? "line-through" : "none",
            textDecorationColor: "var(--ok)",
            opacity: done ? 0.7 : 1,
          }}
        >
          {task.title}
        </div>
        <div
          style={{
            fontSize: 13,
            fontWeight: 800,
            color: "var(--muted)",
            marginTop: 2,
          }}
        >
          +{task.points} pts
        </div>
      </div>
      <span
        className="checkbox"
        style={{
          width: 30,
          height: 30,
          borderRadius: "50%",
          flex: "none",
          border: done ? "0" : "2.5px solid var(--line-2)",
          background: done ? "var(--ok)" : "transparent",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          color: "white",
          transition: "all .18s ease",
        }}
      >
        {done && <Check size={17} />}
      </span>
    </button>
  );
}

/* ---------- minimal inline icons ---------- */
export function Check({ size = 16, w = 3 }: { size?: number; w?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={w}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M5 13l4 4L19 7" />
    </svg>
  );
}
export function X({ size = 16, w = 3 }: { size?: number; w?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={w}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M6 6l12 12M18 6L6 18" />
    </svg>
  );
}
export function Pencil({ size = 16, w = 3 }: { size?: number; w?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={w}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M14.5 5.5l4 4M4 20l4.5-1 9-9-4-4-9 9L4 20z" />
    </svg>
  );
}
export function Bang({ size = 16, w = 3 }: { size?: number; w?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={w}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M12 7v6M12 17v.01" />
    </svg>
  );
}
export function Lock({ size = 14 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.4"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <rect x="4" y="11" width="16" height="9" rx="2.5" />
      <path d="M8 11V8a4 4 0 0 1 8 0v3" />
    </svg>
  );
}
export function Coin({ size = 16 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none">
      <circle cx="12" cy="12" r="9" fill="var(--sun)" />
      <circle
        cx="12"
        cy="12"
        r="6.3"
        fill="none"
        stroke="oklch(0.6 0.13 70)"
        strokeWidth="1.6"
      />
      <path
        d="M12 8.4v7.2M9.7 10.2c.6-1.1 4.3-1.4 4.3.5 0 1.7-4 1.2-4 2.9 0 1.9 3.8 1.5 4.3.4"
        stroke="oklch(0.55 0.13 65)"
        strokeWidth="1.5"
        strokeLinecap="round"
        fill="none"
      />
    </svg>
  );
}
export function Arrow({
  dir = "right",
  size = 18,
}: {
  dir?: "left" | "right" | "up" | "down";
  size?: number;
}) {
  const r = { left: 180, right: 0, up: -90, down: 90 }[dir];
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.6"
      strokeLinecap="round"
      strokeLinejoin="round"
      style={{ transform: `rotate(${r}deg)` }}
    >
      <path d="M5 12h14M13 6l6 6-6 6" />
    </svg>
  );
}

/* points balance pill */
export function PointsPill({ value }: { value: number }) {
  return (
    <span
      className="chip"
      style={{
        background: "var(--surface)",
        borderColor: "var(--line-2)",
        padding: "7px 14px 7px 9px",
        gap: 8,
      }}
    >
      <Coin size={20} />
      <b
        style={{
          fontFamily: "var(--font-display)",
          fontWeight: 600,
          fontSize: 18,
          color: "var(--ink)",
        }}
      >
        {value}
      </b>
      <span
        style={{
          color: "var(--muted)",
          fontWeight: 800,
          fontSize: 12,
          letterSpacing: ".04em",
          textTransform: "uppercase",
        }}
      >
        pts
      </span>
    </span>
  );
}

/* day-status badge used in calendars */
export function DayBadge({
  status,
  size = 24,
}: {
  status: BadgeStatus;
  size?: number;
}) {
  const map: Record<string, { bg: string; icon: ReactNode }> = {
    ok: { bg: "var(--ok)", icon: <Check size={size * 0.6} /> },
    warn: { bg: "var(--warn)", icon: <Bang size={size * 0.6} /> },
    miss: { bg: "var(--miss)", icon: <X size={size * 0.6} /> },
  };
  const m = map[status];
  if (!m) return null;
  return (
    <span
      style={{
        width: size,
        height: size,
        borderRadius: "50%",
        background: m.bg,
        color: "white",
        display: "inline-flex",
        alignItems: "center",
        justifyContent: "center",
      }}
    >
      {m.icon}
    </span>
  );
}
