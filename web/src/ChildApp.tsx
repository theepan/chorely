import { useEffect, useMemo, useRef, useState } from "react";
import { api, badgeStatus } from "./api";
import {
  Avatar,
  PointsPill,
  ProgressRing,
  TaskRow,
  DayBadge,
  Glyph,
  Check,
  X,
  Coin,
} from "./components";
import { Spinner } from "./Spinner";
import { useToast } from "./Toast";
import { DOW, DOW_FULL, themeFor, THEME_COLOR_HEX } from "./constants";
import { useUI } from "./useMediaQuery";
import { ApiError } from "./api";
import type {
  TodaySummary,
  CalendarResponse,
  CalendarDayDetail,
  RewardsResponse,
} from "./types";

type Tab = "today" | "calendar" | "rewards";

function isoMonth(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
}
function isoDate(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(
    d.getDate(),
  ).padStart(2, "0")}`;
}

/** Inject the per-child PWA manifest + theme-color so each installs separately. */
function useChildManifest(slug: string) {
  useEffect(() => {
    let link = document.querySelector<HTMLLinkElement>('link[rel="manifest"]');
    if (!link) {
      link = document.createElement("link");
      link.rel = "manifest";
      document.head.appendChild(link);
    }
    link.href = `/${slug}.webmanifest`;

    let meta = document.querySelector<HTMLMetaElement>(
      'meta[name="theme-color"]',
    );
    if (!meta) {
      meta = document.createElement("meta");
      meta.name = "theme-color";
      document.head.appendChild(meta);
    }
    meta.content = THEME_COLOR_HEX[slug] || "#e0607a";

    document.title = `${slug[0].toUpperCase()}${slug.slice(1)}'s Tasks`;
  }, [slug]);
}

export function ChildApp({ slug }: { slug: string }) {
  const ui = useUI();
  useChildManifest(slug);

  const [tab, setTab] = useState<Tab>("today");
  const [today, setToday] = useState<TodaySummary | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    setError(null);
    setToday(null);
    api
      .today(slug)
      .then((t) => alive && setToday(t))
      .catch((e) => alive && setError(String(e.message || e)));
    return () => {
      alive = false;
    };
  }, [slug]);

  if (error) {
    return (
      <div style={{ padding: 40, textAlign: "center", color: "var(--miss)" }}>
        <b>Couldn’t load {slug}.</b>
        <div style={{ color: "var(--muted)", marginTop: 8 }}>{error}</div>
      </div>
    );
  }
  if (!today) return <Spinner label="Loading…" />;

  const theme = themeFor(today.child.theme);
  const child = {
    initial: today.child.initial,
    name: today.child.name,
    color: theme.color,
    soft: theme.soft,
    soft2: theme.soft2,
  };
  const balance = today.balance;
  const date = new Date(today.date + "T00:00:00");
  const wd = date.getDay();

  const PAD = ui.mobile ? 18 : 34;

  const tabs: { id: Tab; label: string }[] = [
    { id: "today", label: "Today" },
    { id: "calendar", label: ui.mobile ? "Month" : "My month" },
    { id: "rewards", label: "Rewards" },
  ];

  return (
    <div
      className="child"
      style={
        {
          "--accent": theme.color,
          "--accent-ink": theme.ink,
          "--accent-soft": theme.soft,
          "--accent-soft2": theme.soft2,
        } as React.CSSProperties
      }
    >
      {/* header */}
      <div
        style={{
          padding: `${ui.mobile ? 20 : 26}px ${PAD}px 0`,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: 12,
          flexWrap: "wrap",
        }}
      >
        <div
          style={{
            display: "flex",
            alignItems: "center",
            gap: ui.mobile ? 11 : 15,
            minWidth: 0,
          }}
        >
          <Avatar child={child} size={ui.mobile ? 46 : 56} ring />
          <div style={{ minWidth: 0 }}>
            <h1
              style={{
                fontSize: ui.mobile ? 23 : 30,
                lineHeight: 1.05,
                whiteSpace: "nowrap",
              }}
            >
              Hi, {child.name}!
            </h1>
            <div
              style={{
                fontWeight: 800,
                color: "var(--muted)",
                marginTop: 4,
                fontSize: ui.mobile ? 12.5 : 14,
                whiteSpace: "nowrap",
              }}
            >
              {ui.mobile
                ? `${DOW[wd]} · ${date.toLocaleDateString(undefined, { month: "short", day: "numeric" })}`
                : `${DOW_FULL[wd]} · ${date.toLocaleDateString(undefined, { month: "long", day: "numeric" })}`}
            </div>
          </div>
        </div>
        <PointsPill value={balance} />
      </div>

      {/* tabs */}
      <div
        style={{
          padding: `16px ${PAD}px 0`,
          display: "flex",
          gap: 7,
          overflowX: "auto",
        }}
      >
        {tabs.map((t) => (
          <button
            key={t.id}
            onClick={() => setTab(t.id)}
            aria-pressed={tab === t.id}
            style={{
              border: 0,
              background: tab === t.id ? "var(--accent)" : "var(--surface-2)",
              flex: "none",
              whiteSpace: "nowrap",
              color: tab === t.id ? "white" : "var(--ink-2)",
              fontWeight: 800,
              fontSize: ui.mobile ? 14 : 14.5,
              padding: ui.mobile ? "9px 18px" : "10px 20px",
              borderRadius: 999,
              boxShadow: tab === t.id ? "var(--sh-sm)" : "none",
              transition: "color .15s, box-shadow .15s",
            }}
          >
            {t.label}
          </button>
        ))}
      </div>

      <div
        className="fade-up"
        key={tab}
        style={{ padding: `20px ${PAD}px ${ui.mobile ? 86 : 40}px` }}
      >
        {tab === "today" && (
          <ChildToday slug={slug} today={today} setToday={setToday} ui={ui} />
        )}
        {tab === "calendar" && <ChildCalendar slug={slug} ui={ui} />}
        {tab === "rewards" && <ChildRewards slug={slug} ui={ui} />}
      </div>
    </div>
  );
}

function ChildToday({
  slug,
  today,
  setToday,
  ui,
}: {
  slug: string;
  today: TodaySummary;
  setToday: (t: TodaySummary) => void;
  ui: ReturnType<typeof useUI>;
}) {
  const inflight = useRef<Set<number>>(new Set());
  const { doneCount, total, allDone, earnedToday, tasks } = today;
  const remaining = total - doneCount;
  const narrow = ui.narrow;
  const topDir = ui.tablet ? "row" : "column";

  // Optimistic toggle: flip the checkbox instantly, then reconcile with the
  // server's authoritative summary (or revert on failure). Multiple chores can
  // be checked in quick succession; only a duplicate call for the *same*
  // assignment is suppressed while its request is in flight.
  async function toggle(assignmentId: number) {
    if (inflight.current.has(assignmentId)) return;
    const prev = today;
    const task = prev.tasks.find((t) => t.assignmentId === assignmentId);
    if (!task) return;

    const willComplete = !task.completed;
    const delta = willComplete ? task.points : -task.points;
    const newTasks = prev.tasks.map((t) =>
      t.assignmentId === assignmentId ? { ...t, completed: willComplete } : t,
    );
    const newDone = newTasks.filter((t) => t.completed).length;
    setToday({
      ...prev,
      tasks: newTasks,
      doneCount: newDone,
      allDone: prev.total > 0 && newDone === prev.total,
      earnedToday: Math.max(0, prev.earnedToday + delta),
      balance: Math.max(0, prev.balance + delta),
    });

    inflight.current.add(assignmentId);
    try {
      const updated = await api.toggleAssignment(slug, assignmentId);
      setToday(updated); // reconcile with server truth
    } catch {
      setToday(prev); // revert on failure
    } finally {
      inflight.current.delete(assignmentId);
    }
  }

  const topBlock = (
    <div
      style={{
        display: "flex",
        flexDirection: topDir,
        gap: ui.mobile ? 14 : 18,
        ...(narrow ? {} : { position: "sticky", top: 0 }),
      }}
    >
      <div
        className="card"
        style={{
          flex: 1,
          padding: ui.mobile ? "22px 18px" : "26px 22px",
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          gap: 8,
          borderColor: "var(--accent-soft2)",
        }}
      >
        <ProgressRing
          value={doneCount}
          total={total}
          size={ui.mobile ? 122 : 150}
          color="var(--accent)"
        />
        <div
          style={{
            marginTop: 6,
            fontWeight: 800,
            color: "var(--muted)",
            fontSize: 14,
            textAlign: "center",
          }}
        >
          {earnedToday > 0 ? (
            <>
              Earned today{" "}
              <b style={{ color: "var(--ink)" }}>+{earnedToday} pts</b>
            </>
          ) : (
            "Let’s get started!"
          )}
        </div>
      </div>
      <div style={{ flex: 1, display: "flex" }}>
        <RewardBanner allDone={allDone} remaining={remaining} />
      </div>
    </div>
  );

  const tasksBlock = (
    <div>
      <div
        style={{
          display: "flex",
          alignItems: "baseline",
          justifyContent: "space-between",
          marginBottom: 14,
          gap: 12,
        }}
      >
        <h2 style={{ fontSize: ui.mobile ? 18 : 20, whiteSpace: "nowrap" }}>
          Today’s chores
        </h2>
        <span
          style={{
            fontWeight: 800,
            color: "var(--muted)",
            fontSize: 14,
            whiteSpace: "nowrap",
          }}
        >
          {doneCount} of {total} done
        </span>
      </div>
      {total === 0 ? (
        <div
          className="card"
          style={{
            padding: 40,
            textAlign: "center",
            color: "var(--muted)",
            fontWeight: 800,
          }}
        >
          No chores today — enjoy your day! 🎉
        </div>
      ) : (
        <div style={{ display: "flex", flexDirection: "column", gap: 11 }}>
          {tasks.map((t) => (
            <TaskRow
              key={t.assignmentId}
              task={t}
              done={t.completed}
              onToggle={() => toggle(t.assignmentId)}
            />
          ))}
        </div>
      )}
    </div>
  );

  if (narrow) {
    return (
      <div style={{ display: "flex", flexDirection: "column", gap: 20 }}>
        {topBlock}
        {tasksBlock}
      </div>
    );
  }
  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "320px 1fr",
        gap: 24,
        alignItems: "start",
      }}
    >
      {topBlock}
      {tasksBlock}
    </div>
  );
}

function RewardBanner({
  allDone,
  remaining,
}: {
  allDone: boolean;
  remaining: number;
}) {
  if (allDone) {
    return (
      <div
        className="card"
        style={{
          width: "100%",
          padding: "22px 22px",
          textAlign: "center",
          background: "linear-gradient(160deg, var(--ok-soft), var(--surface))",
          borderColor: "var(--ok)",
          position: "relative",
          overflow: "hidden",
          display: "flex",
          flexDirection: "column",
          justifyContent: "center",
        }}
      >
        <div style={{ fontSize: 40, animation: "floaty 3s ease-in-out infinite" }}>
          🎉
        </div>
        <h3 style={{ fontSize: 21, marginTop: 6, color: "var(--ink)" }}>
          You’re all done!
        </h3>
        <p
          style={{
            fontWeight: 800,
            color: "var(--ink-2)",
            margin: "8px 0 14px",
            fontSize: 14.5,
            lineHeight: 1.4,
          }}
        >
          Free time unlocked for today.
        </p>
        <div
          style={{
            display: "flex",
            gap: 10,
            justifyContent: "center",
            flexWrap: "wrap",
          }}
        >
          <span className="chip" style={{ background: "var(--surface)", fontSize: 14 }}>
            📺 TV time
          </span>
          <span className="chip" style={{ background: "var(--surface)", fontSize: 14 }}>
            👫 Friends
          </span>
        </div>
      </div>
    );
  }
  return (
    <div
      className="card"
      style={{
        width: "100%",
        padding: "22px",
        textAlign: "center",
        borderStyle: "dashed",
        borderColor: "var(--line-2)",
        display: "flex",
        flexDirection: "column",
        justifyContent: "center",
      }}
    >
      <div
        style={{
          display: "flex",
          justifyContent: "center",
          gap: 10,
          marginBottom: 12,
          opacity: 0.5,
          filter: "grayscale(.5)",
        }}
      >
        <span style={{ fontSize: 30 }}>📺</span>
        <span style={{ fontSize: 30 }}>👫</span>
      </div>
      <h3 style={{ fontSize: 17, color: "var(--ink-2)" }}>
        {remaining} more to unlock
        <br />
        your free time
      </h3>
      <p
        style={{
          fontWeight: 800,
          color: "var(--muted)",
          margin: "8px 0 0",
          fontSize: 13.5,
        }}
      >
        Finish today’s chores for TV &amp; hangout time
      </p>
    </div>
  );
}

function ChildCalendar({
  slug,
  ui,
}: {
  slug: string;
  ui: ReturnType<typeof useUI>;
}) {
  const now = useMemo(() => new Date(), []);
  const [cal, setCal] = useState<CalendarResponse | null>(null);
  const [open, setOpen] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    setCal(null);
    api
      .calendar(slug, isoMonth(now))
      .then((c) => alive && setCal(c))
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [slug, now]);

  if (!cal) return <Spinner label="Loading month…" />;

  const Y = now.getFullYear();
  const M = now.getMonth();
  const first = new Date(Y, M, 1).getDay();
  const daysInMonth = new Date(Y, M + 1, 0).getDate();
  const gap = ui.mobile ? 5 : 8;
  const badge = ui.mobile ? 20 : 26;

  const byDate = new Map(cal.days.map((d) => [d.date, d]));
  const todayStr = isoDate(now);

  const cells: React.ReactNode[] = [];
  for (let i = 0; i < first; i++) cells.push(<div key={"e" + i} />);
  for (let day = 1; day <= daysInMonth; day++) {
    const d = new Date(Y, M, day);
    const ds = isoDate(d);
    const info = byDate.get(ds);
    const isToday = ds === todayStr;
    const isFuture = d > now && !isToday;
    const total = info?.total ?? 0;
    const status = isFuture || !info ? "none" : badgeStatus(info.status);
    const clickable = total > 0;

    cells.push(
      <button
        key={day}
        onClick={() => (clickable ? setOpen(ds) : undefined)}
        disabled={!clickable}
        style={{
          aspectRatio: "1",
          borderRadius: ui.mobile ? 12 : 16,
          border: "1px solid var(--line)",
          background: isToday ? "var(--accent-soft)" : "var(--surface)",
          outline: isToday ? "2px solid var(--accent)" : "none",
          outlineOffset: -2,
          position: "relative",
          cursor: clickable ? "pointer" : "default",
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          justifyContent: "center",
          gap: ui.mobile ? 3 : 6,
          opacity: isFuture ? 0.5 : 1,
          transition: "transform .12s",
        }}
      >
        <span
          style={{
            fontWeight: 800,
            fontSize: ui.mobile ? 12.5 : 14,
            color: isToday ? "var(--accent-ink)" : "var(--ink-2)",
          }}
        >
          {day}
        </span>
        {status !== "none" ? (
          <DayBadge status={status} size={badge} />
        ) : (
          <span
            style={{
              width: 7,
              height: 7,
              borderRadius: "50%",
              background: "var(--line-2)",
              opacity: total ? 1 : 0.4,
            }}
          />
        )}
      </button>,
    );
  }

  return (
    <div style={{ maxWidth: 680, margin: "0 auto" }}>
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          marginBottom: 16,
          gap: 12,
          flexWrap: "wrap",
        }}
      >
        <h2 style={{ fontSize: 22, whiteSpace: "nowrap" }}>
          {now.toLocaleDateString(undefined, {
            month: "long",
            year: "numeric",
          })}
        </h2>
        <div
          style={{
            display: "flex",
            gap: 14,
            fontSize: 12.5,
            fontWeight: 800,
            color: "var(--muted)",
            flexWrap: "wrap",
          }}
        >
          <span style={{ display: "flex", alignItems: "center", gap: 6 }}>
            <DayBadge status="ok" size={18} /> All done
          </span>
          <span style={{ display: "flex", alignItems: "center", gap: 6 }}>
            <DayBadge status="warn" size={18} /> Some
          </span>
          <span style={{ display: "flex", alignItems: "center", gap: 6 }}>
            <DayBadge status="miss" size={18} /> None
          </span>
        </div>
      </div>
      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(7,1fr)",
          gap,
          marginBottom: 8,
        }}
      >
        {DOW.map((d) => (
          <div
            key={d}
            style={{
              textAlign: "center",
              fontWeight: 800,
              fontSize: ui.mobile ? 10.5 : 12,
              color: "var(--muted)",
              textTransform: "uppercase",
              letterSpacing: ".04em",
            }}
          >
            {ui.mobile ? d[0] : d}
          </div>
        ))}
      </div>
      <div
        style={{ display: "grid", gridTemplateColumns: "repeat(7,1fr)", gap }}
      >
        {cells}
      </div>

      {open != null && (
        <DayDetail slug={slug} date={open} onClose={() => setOpen(null)} />
      )}
    </div>
  );
}

function DayDetail({
  slug,
  date,
  onClose,
}: {
  slug: string;
  date: string;
  onClose: () => void;
}) {
  const [detail, setDetail] = useState<CalendarDayDetail | null>(null);

  useEffect(() => {
    let alive = true;
    api
      .calendarDay(slug, date)
      .then((d) => alive && setDetail(d))
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [slug, date]);

  const d = new Date(date + "T00:00:00");
  const status = detail ? badgeStatus(detail.status) : "none";

  return (
    <div
      onClick={onClose}
      style={{
        position: "fixed",
        inset: 0,
        background: "oklch(0.3 0.02 60 / .22)",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        zIndex: 50,
        padding: 20,
      }}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className="card fade-up"
        style={{
          width: "min(360px, 92%)",
          padding: 22,
          boxShadow: "var(--sh-lg)",
          maxHeight: "88%",
          overflowY: "auto",
        }}
      >
        <div
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            marginBottom: 6,
            gap: 8,
          }}
        >
          <h3 style={{ fontSize: 18 }}>
            {d.toLocaleDateString(undefined, {
              weekday: "long",
              month: "short",
              day: "numeric",
            })}
          </h3>
          <button
            onClick={onClose}
            className="btn ghost sm"
            style={{ padding: 8, borderRadius: "50%", flex: "none" }}
          >
            <X size={15} />
          </button>
        </div>
        {!detail ? (
          <Spinner />
        ) : (
          <>
            <div
              style={{
                display: "flex",
                alignItems: "center",
                gap: 8,
                marginBottom: 14,
              }}
            >
              {status !== "none" && <DayBadge status={status} size={22} />}
              <span
                style={{ fontWeight: 800, color: "var(--muted)", fontSize: 14 }}
              >
                {detail.done} of {detail.total} chores done
              </span>
            </div>
            <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
              {detail.tasks.map((t, i) => (
                <div
                  key={i}
                  style={{
                    display: "flex",
                    alignItems: "center",
                    gap: 11,
                    padding: "9px 11px",
                    borderRadius: 12,
                    background: t.completed
                      ? "var(--ok-soft)"
                      : "var(--miss-soft)",
                  }}
                >
                  <Glyph emoji={t.emoji} size={32} radius={10} bg="var(--surface)" />
                  <span
                    style={{
                      flex: 1,
                      fontWeight: 800,
                      fontSize: 14.5,
                      color: "var(--ink)",
                    }}
                  >
                    {t.title}
                  </span>
                  <span
                    style={{ color: t.completed ? "var(--ok)" : "var(--miss)" }}
                  >
                    {t.completed ? <Check size={18} /> : <X size={16} />}
                  </span>
                </div>
              ))}
            </div>
          </>
        )}
      </div>
    </div>
  );
}

function ChildRewards({
  slug,
  ui,
}: {
  slug: string;
  ui: ReturnType<typeof useUI>;
}) {
  const flash = useToast();
  const [data, setData] = useState<RewardsResponse | null>(null);
  const [busy, setBusy] = useState<number | null>(null);

  function load() {
    api
      .rewards(slug)
      .then(setData)
      .catch(() => {});
  }
  useEffect(() => {
    let alive = true;
    setData(null);
    api
      .rewards(slug)
      .then((d) => alive && setData(d))
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [slug]);

  if (!data) return <Spinner label="Loading rewards…" />;

  const bal = data.balance;
  const cols = ui.mobile ? 2 : ui.narrow ? 3 : 4;

  async function redeem(rewardId: number, title: string, cost: number) {
    if (busy != null) return;
    setBusy(rewardId);
    try {
      const res = await api.redeem(slug, rewardId);
      flash(`Redeemed “${title}” for ${cost} pts`);
      setData((prev) =>
        prev
          ? {
              balance: res.balance,
              rewards: prev.rewards.map((r) => ({
                ...r,
                affordable: res.balance >= r.cost,
              })),
            }
          : prev,
      );
      load();
    } catch (e) {
      if (e instanceof ApiError && e.status === 402) {
        flash("Not enough points yet — keep going!");
      } else {
        flash("Couldn’t redeem — try again.");
      }
    } finally {
      setBusy(null);
    }
  }

  return (
    <div>
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          marginBottom: 16,
          gap: 12,
          flexWrap: "wrap",
        }}
      >
        <div>
          <h2 style={{ fontSize: 22 }}>Rewards store</h2>
          <p
            style={{
              fontWeight: 800,
              color: "var(--muted)",
              margin: "4px 0 0",
              fontSize: 14,
            }}
          >
            Spend the points you earn from chores
          </p>
        </div>
        <PointsPill value={bal} />
      </div>
      <div
        style={{
          display: "grid",
          gridTemplateColumns: `repeat(${cols},1fr)`,
          gap: 14,
        }}
      >
        {data.rewards.map((rw) => {
          const can = rw.affordable;
          return (
            <div
              key={rw.id}
              className="card"
              style={{
                padding: "18px 16px",
                textAlign: "center",
                opacity: can ? 1 : 0.62,
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                gap: 10,
              }}
            >
              <Glyph
                emoji={rw.emoji}
                size={56}
                radius={18}
                bg="var(--accent-soft)"
                border="var(--accent-soft2)"
              />
              <div
                style={{
                  fontWeight: 800,
                  fontSize: 15,
                  color: "var(--ink)",
                  minHeight: 38,
                  display: "flex",
                  alignItems: "center",
                }}
              >
                {rw.title}
              </div>
              <button
                onClick={() => can && redeem(rw.id, rw.title, rw.cost)}
                disabled={!can || busy != null}
                className="btn sm"
                style={{
                  background: can ? "var(--accent)" : "var(--surface-2)",
                  color: can ? "white" : "var(--muted)",
                  width: "100%",
                  justifyContent: "center",
                }}
              >
                <Coin size={16} /> {rw.cost}
              </button>
            </div>
          );
        })}
      </div>
    </div>
  );
}
