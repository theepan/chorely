import { useEffect, useMemo, useState } from "react";
import type { CSSProperties, FormEvent } from "react";
import { api } from "./api";
import { Avatar, Glyph, Lock, Check, X, Coin, Pencil } from "./components";
import { Spinner } from "./Spinner";
import { DOW, THEMES } from "./constants";
import { useUI } from "./useMediaQuery";
import { themeFor } from "./constants";
import type {
  ScheduleResponse,
  ScheduleRule,
  ParentChild,
  CatalogTask,
  ParentReward,
} from "./types";

type Section = "plan" | "kids" | "catalog" | "rewards";

/* Shared form styling for the parent add/edit forms (no new component lib). */
const inputStyle: CSSProperties = {
  height: 40,
  padding: "0 12px",
  borderRadius: 12,
  border: "1.5px solid var(--line-2)",
  background: "var(--surface)",
  color: "var(--ink)",
  fontWeight: 800,
  fontSize: 14,
  fontFamily: "inherit",
  width: "100%",
  boxSizing: "border-box",
};

const fieldLabel: CSSProperties = {
  display: "flex",
  flexDirection: "column",
  gap: 6,
  fontSize: 12,
  fontWeight: 800,
  color: "var(--muted)",
};

const cornerBtn: CSSProperties = {
  position: "absolute",
  top: 8,
  width: 24,
  height: 24,
  display: "flex",
  alignItems: "center",
  justifyContent: "center",
  borderRadius: 8,
  border: "1px solid var(--line)",
  background: "var(--surface)",
  color: "var(--muted)",
  cursor: "pointer",
};

export function ParentApp() {
  const ui = useUI();
  const [unlocked, setUnlocked] = useState<boolean | null>(null);
  const [section, setSection] = useState<Section>("plan");

  // Probe the session: if /schedule succeeds we already have a parent cookie.
  useEffect(() => {
    let alive = true;
    api
      .schedule()
      .then(() => alive && setUnlocked(true))
      .catch(() => alive && setUnlocked(false));
    return () => {
      alive = false;
    };
  }, []);

  const PAD = ui.mobile ? 18 : 34;

  if (unlocked == null) return <Spinner />;
  if (!unlocked) return <PinGate onUnlock={() => setUnlocked(true)} />;

  const sections: { id: Section; label: string }[] = [
    { id: "plan", label: ui.mobile ? "Plan" : "Weekly plan" },
    { id: "kids", label: "Kids" },
    { id: "catalog", label: ui.mobile ? "Catalog" : "Chore catalog" },
    { id: "rewards", label: ui.mobile ? "Rewards" : "Rewards store" },
  ];

  async function lock() {
    try {
      await api.logout();
    } catch {
      /* ignore */
    }
    setUnlocked(false);
  }

  return (
    <div style={{ "--accent": "var(--grape)" } as CSSProperties}>
      <div
        style={{
          padding: `${ui.mobile ? 20 : 24}px ${PAD}px 0`,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: 12,
        }}
      >
        <div
          style={{ display: "flex", alignItems: "center", gap: 13, minWidth: 0 }}
        >
          <span
            style={{
              width: 48,
              height: 48,
              borderRadius: 16,
              background: "var(--grape-soft)",
              color: "var(--grape)",
              flex: "none",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Lock size={22} />
          </span>
          <div style={{ minWidth: 0 }}>
            <h1 style={{ fontSize: ui.mobile ? 22 : 26, lineHeight: 1.05 }}>
              Parent area
            </h1>
            <div
              style={{
                fontWeight: 800,
                color: "var(--muted)",
                marginTop: 4,
                fontSize: 13.5,
              }}
            >
              Plan chores &amp; manage rewards
            </div>
          </div>
        </div>
        <button onClick={lock} className="btn ghost sm" style={{ flex: "none" }}>
          <Lock size={14} /> Lock
        </button>
      </div>

      <div
        style={{
          padding: `16px ${PAD}px 0`,
          display: "flex",
          gap: ui.mobile ? 14 : 8,
          borderBottom: "1px solid var(--line)",
          marginTop: 14,
          overflowX: "auto",
        }}
      >
        {sections.map((s) => (
          <button
            key={s.id}
            onClick={() => setSection(s.id)}
            style={{
              border: 0,
              background: "transparent",
              fontWeight: 800,
              fontSize: 15,
              padding: "10px 6px 14px",
              flex: "none",
              whiteSpace: "nowrap",
              color: section === s.id ? "var(--grape)" : "var(--muted)",
              position: "relative",
              borderBottom:
                section === s.id
                  ? "3px solid var(--grape)"
                  : "3px solid transparent",
              marginBottom: -1,
            }}
          >
            {s.label}
          </button>
        ))}
      </div>

      <div
        className="fade-up"
        key={section}
        style={{ padding: `24px ${PAD}px ${ui.mobile ? 86 : 44}px` }}
      >
        {section === "plan" && <WeeklyPlan ui={ui} />}
        {section === "kids" && <KidsManager ui={ui} />}
        {section === "catalog" && <CatalogManager ui={ui} />}
        {section === "rewards" && <RewardsManager ui={ui} />}
      </div>
    </div>
  );
}

/* ---------------- PIN gate ---------------- */
function PinGate({ onUnlock }: { onUnlock: () => void }) {
  const [val, setVal] = useState("");
  const [err, setErr] = useState(false);
  const [checking, setChecking] = useState(false);

  function submit(pin: string) {
    setChecking(true);
    api
      .login(pin)
      .then(() => onUnlock())
      .catch(() => {
        setErr(true);
        setVal("");
      })
      .finally(() => setChecking(false));
  }

  function push(d: string) {
    if (checking) return;
    setErr(false);
    setVal((prev) => {
      if (prev.length >= 4) return prev;
      const nv = prev + d;
      if (nv.length === 4) {
        setTimeout(() => submit(nv), 180);
      }
      return nv;
    });
  }

  return (
    <div
      style={{
        minHeight: "70vh",
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "center",
        gap: 24,
        padding: "40px 20px",
      }}
    >
      <span
        style={{
          width: 64,
          height: 64,
          borderRadius: 20,
          background: "var(--grape-soft)",
          color: "var(--grape)",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
        }}
      >
        <Lock size={28} />
      </span>
      <div style={{ textAlign: "center" }}>
        <h1 style={{ fontSize: 26 }}>Enter parent PIN</h1>
        <p
          style={{
            fontWeight: 800,
            color: "var(--muted)",
            margin: "6px 0 0",
            fontSize: 14,
          }}
        >
          Kids’ pages stay open — this area is just for grown-ups
        </p>
      </div>
      <div style={{ display: "flex", gap: 14, animation: err ? "shake .4s" : "none" }}>
        {[0, 1, 2, 3].map((i) => (
          <span
            key={i}
            style={{
              width: 18,
              height: 18,
              borderRadius: "50%",
              background: i < val.length ? "var(--grape)" : "transparent",
              border: "2.5px solid " + (err ? "var(--miss)" : "var(--line-2)"),
              transition: "all .15s",
            }}
          />
        ))}
      </div>
      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(3, 72px)",
          gap: 12,
        }}
      >
        {[1, 2, 3, 4, 5, 6, 7, 8, 9].map((n) => (
          <button key={n} onClick={() => push(String(n))} className="keypad">
            {n}
          </button>
        ))}
        <span />
        <button onClick={() => push("0")} className="keypad">
          0
        </button>
        <button
          onClick={() => setVal((v) => v.slice(0, -1))}
          className="keypad"
          style={{ fontSize: 18 }}
        >
          ⌫
        </button>
      </div>
    </div>
  );
}

/* ---------- schedule helpers ---------- */

/** Build childId -> weekday -> taskId[] from the flat rules list. */
export function rulesToSchedule(
  rules: ScheduleRule[],
): Record<number, Record<number, number[]>> {
  const out: Record<number, Record<number, number[]>> = {};
  for (const r of rules) {
    (out[r.childId] ||= {});
    (out[r.childId][r.weekday] ||= []).push(r.taskId);
  }
  return out;
}

function hasRule(
  rules: ScheduleRule[],
  childId: number,
  weekday: number,
  taskId: number,
): boolean {
  return rules.some(
    (r) => r.childId === childId && r.weekday === weekday && r.taskId === taskId,
  );
}

/* ---------------- Weekly plan ---------------- */
function WeeklyPlan({ ui }: { ui: ReturnType<typeof useUI> }) {
  const [data, setData] = useState<ScheduleResponse | null>(null);
  const [mode, setMode] = useState<"grid" | "schedule" | "board">("grid");
  const [childId, setChildId] = useState<number | null>(null);

  useEffect(() => {
    let alive = true;
    api
      .schedule()
      .then((d) => {
        if (!alive) return;
        setData(d);
        if (d.children[0]) setChildId(d.children[0].id);
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, []);

  async function toggle(cid: number, weekday: number, taskId: number) {
    try {
      const res = await api.scheduleToggle(cid, weekday, taskId);
      setData((prev) => (prev ? { ...prev, rules: res.rules } : prev));
    } catch {
      /* ignore */
    }
  }

  if (!data) return <Spinner label="Loading plan…" />;

  const modes = [
    { id: "grid" as const, label: "Grid", hint: "Tasks × weekdays — toggle each child per cell" },
    { id: "schedule" as const, label: "Schedule", hint: "A row per chore with day chips" },
    { id: "board" as const, label: "Board", hint: "Drag chores onto day columns" },
  ];
  const active = modes.find((m) => m.id === mode)!;
  const child = data.children.find((c) => c.id === childId) || data.children[0];

  return (
    <div>
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          flexWrap: "wrap",
          gap: 14,
          marginBottom: 6,
        }}
      >
        <div style={{ flex: "1 1 280px" }}>
          <h2 style={{ fontSize: 22 }}>Set chores by weekday</h2>
          <p
            style={{
              fontWeight: 800,
              color: "var(--muted)",
              margin: "4px 0 0",
              fontSize: 14,
            }}
          >
            {active.hint}
          </p>
        </div>
        <div
          style={{
            display: "flex",
            gap: 4,
            background: "var(--surface-2)",
            padding: 4,
            borderRadius: 999,
            flex: ui.mobile ? "1 1 100%" : "none",
          }}
        >
          {modes.map((m) => {
            const on = mode === m.id;
            return (
              <button
                key={m.id}
                onClick={() => setMode(m.id)}
                style={{
                  border: 0,
                  fontFamily: "var(--font-body)",
                  fontWeight: 800,
                  fontSize: 14,
                  padding: "9px 18px",
                  borderRadius: 999,
                  cursor: "pointer",
                  transition: "color .15s, box-shadow .15s",
                  flex: ui.mobile ? 1 : "none",
                  backgroundColor: on ? "var(--surface)" : "transparent",
                  color: on ? "var(--ink)" : "var(--ink-2)",
                  boxShadow: on ? "var(--sh-sm)" : "none",
                }}
              >
                {m.label}
              </button>
            );
          })}
        </div>
      </div>

      {mode !== "grid" && (
        <div style={{ display: "flex", gap: 8, margin: "14px 0 18px" }}>
          {data.children.map((c) => {
            const th = themeFor(c.theme);
            const on = child?.id === c.id;
            return (
              <button
                key={c.id}
                onClick={() => setChildId(c.id)}
                style={{
                  border: 0,
                  display: "flex",
                  alignItems: "center",
                  gap: 9,
                  padding: "8px 16px 8px 8px",
                  borderRadius: 999,
                  background: on ? th.soft : "var(--surface-2)",
                  boxShadow: on ? "inset 0 0 0 2px " + th.color : "none",
                  fontWeight: 800,
                  color: "var(--ink)",
                  fontSize: 14.5,
                }}
              >
                <Avatar
                  child={{ initial: c.initial, color: th.color, soft: th.soft, soft2: th.soft2 }}
                  size={30}
                />{" "}
                {c.name}
              </button>
            );
          })}
        </div>
      )}

      <div className="fade-up" key={mode}>
        {mode === "grid" && (
          <GridPlanner data={data} onToggle={toggle} />
        )}
        {mode === "schedule" && child && (
          <SchedulePlanner data={data} child={child} onToggle={toggle} ui={ui} />
        )}
        {mode === "board" && child && (
          <BoardPlanner data={data} child={child} onToggle={toggle} ui={ui} />
        )}
      </div>
    </div>
  );
}

const thL: CSSProperties = {
  padding: "12px 8px 8px",
  textAlign: "center",
  borderBottom: "1px solid var(--line)",
  background: "var(--surface)",
  position: "sticky",
  top: 0,
};

/* Direction A — matrix grid */
function GridPlanner({
  data,
  onToggle,
}: {
  data: ScheduleResponse;
  onToggle: (cid: number, wd: number, tid: number) => void;
}) {
  const kids = data.children;
  const themes = useMemo(
    () => Object.fromEntries(kids.map((c) => [c.id, themeFor(c.theme)])),
    [kids],
  );
  const tasks = data.tasks.filter((t) => t.active);

  function cellCount(wd: number) {
    return kids.reduce(
      (s, c) =>
        s + data.rules.filter((r) => r.childId === c.id && r.weekday === wd).length,
      0,
    );
  }

  return (
    <div
      style={{
        overflowX: "auto",
        border: "1px solid var(--line)",
        borderRadius: "var(--r)",
        boxShadow: "var(--sh-sm)",
      }}
    >
      <table style={{ borderCollapse: "collapse", width: "100%", minWidth: 760 }}>
        <thead>
          <tr>
            <th style={{ ...thL, textAlign: "left", paddingLeft: 18 }}>Chore</th>
            {DOW.map((d, wd) => (
              <th key={wd} style={thL}>
                <div style={{ fontWeight: 800, fontSize: 13, color: "var(--ink-2)" }}>
                  {d}
                </div>
                <div
                  style={{
                    fontSize: 11,
                    fontWeight: 800,
                    color: "var(--muted)",
                    marginTop: 3,
                  }}
                >
                  {cellCount(wd)} chores
                </div>
              </th>
            ))}
          </tr>
          <tr>
            <td
              style={{
                borderBottom: "1px solid var(--line)",
                padding: "4px 18px 8px",
                fontSize: 11,
                fontWeight: 800,
                color: "var(--muted)",
              }}
            >
              <span style={{ display: "flex", gap: 12 }}>
                {kids.map((c) => (
                  <span
                    key={c.id}
                    style={{ display: "flex", alignItems: "center", gap: 5 }}
                  >
                    <span
                      style={{
                        width: 11,
                        height: 11,
                        borderRadius: "50%",
                        background: themes[c.id].color,
                      }}
                    />
                    {c.name}
                  </span>
                ))}
              </span>
            </td>
            {DOW.map((_, wd) => (
              <td key={wd} style={{ borderBottom: "1px solid var(--line)" }} />
            ))}
          </tr>
        </thead>
        <tbody>
          {tasks.map((t, ri) => (
            <tr
              key={t.id}
              style={{ background: ri % 2 ? "var(--surface)" : "var(--surface-2)" }}
            >
              <td
                style={{
                  padding: "10px 18px",
                  display: "flex",
                  alignItems: "center",
                  gap: 10,
                  whiteSpace: "nowrap",
                }}
              >
                <Glyph emoji={t.emoji} size={32} radius={10} />
                <span style={{ fontWeight: 800, fontSize: 14.5 }}>{t.title}</span>
              </td>
              {DOW.map((_, wd) => (
                <td
                  key={wd}
                  style={{ textAlign: "center", borderLeft: "1px solid var(--line)" }}
                >
                  <div
                    style={{
                      display: "flex",
                      gap: 6,
                      justifyContent: "center",
                      padding: "6px 0",
                    }}
                  >
                    {kids.map((c) => {
                      const on = hasRule(data.rules, c.id, wd, t.id);
                      const th = themes[c.id];
                      return (
                        <button
                          key={c.id}
                          onClick={() => onToggle(c.id, wd, t.id)}
                          title={c.name}
                          style={{
                            width: 26,
                            height: 26,
                            borderRadius: "50%",
                            cursor: "pointer",
                            border: on ? "0" : "2px solid var(--line-2)",
                            background: on ? th.color : "transparent",
                            color: "white",
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "center",
                            transition: "all .14s",
                          }}
                        >
                          {on ? (
                            <Check size={14} />
                          ) : (
                            <span
                              style={{
                                fontSize: 11,
                                fontWeight: 800,
                                color: "var(--muted)",
                              }}
                            >
                              {c.initial}
                            </span>
                          )}
                        </button>
                      );
                    })}
                  </div>
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

/* Direction B — per-child schedule, day chips per chore */
function SchedulePlanner({
  data,
  child,
  onToggle,
  ui,
}: {
  data: ScheduleResponse;
  child: ParentChild;
  onToggle: (cid: number, wd: number, tid: number) => void;
  ui: ReturnType<typeof useUI>;
}) {
  const stack = ui.narrow;
  const th = themeFor(child.theme);
  const [adding, setAdding] = useState(false);
  const today = new Date().getDay();

  const assignedIds = useMemo(() => {
    const set = new Set<number>();
    data.rules.forEach((r) => {
      if (r.childId === child.id) set.add(r.taskId);
    });
    return set;
  }, [data.rules, child.id]);

  const tasks = data.tasks.filter((t) => t.active);
  const rows = tasks.filter((t) => assignedIds.has(t.id));
  const addable = tasks.filter((t) => !assignedIds.has(t.id));

  function ChipRow({ t }: { t: CatalogTask }) {
    return (
      <div
        className="card"
        style={{
          padding: "13px 16px",
          display: "flex",
          alignItems: stack ? "stretch" : "center",
          flexDirection: stack ? "column" : "row",
          gap: stack ? 12 : 14,
          borderColor: "var(--line)",
        }}
      >
        <div
          style={{ display: "flex", alignItems: "center", gap: 14, flex: 1, minWidth: 0 }}
        >
          <Glyph emoji={t.emoji} size={40} radius={13} />
          <div style={{ flex: 1, minWidth: 0 }}>
            <div style={{ fontWeight: 800, fontSize: 15.5 }}>{t.title}</div>
            <div style={{ fontSize: 12.5, fontWeight: 800, color: "var(--muted)" }}>
              +{t.points} pts
            </div>
          </div>
        </div>
        <div style={{ display: "flex", gap: 6, ...(stack ? {} : { flex: "none" }) }}>
          {DOW.map((d, wd) => {
            const on = hasRule(data.rules, child.id, wd, t.id);
            return (
              <button
                key={wd}
                onClick={() => onToggle(child.id, wd, t.id)}
                style={{
                  width: stack ? "auto" : 40,
                  flex: stack ? 1 : "none",
                  height: 40,
                  borderRadius: 13,
                  cursor: "pointer",
                  fontWeight: 800,
                  fontSize: 13,
                  border: on ? "0" : "1.5px solid var(--line-2)",
                  background: on ? th.color : "var(--surface)",
                  color: on ? "white" : "var(--muted)",
                  transition: "all .14s",
                }}
              >
                {d[0]}
              </button>
            );
          })}
        </div>
      </div>
    );
  }

  return (
    <div style={{ maxWidth: 760 }}>
      <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
        {rows.map((t) => (
          <ChipRow key={t.id} t={t} />
        ))}
        {rows.length === 0 && (
          <div
            className="card"
            style={{
              padding: 30,
              textAlign: "center",
              color: "var(--muted)",
              fontWeight: 800,
            }}
          >
            No chores yet — add one below.
          </div>
        )}
      </div>
      <button
        onClick={() => setAdding((a) => !a)}
        className="btn ghost"
        style={{ marginTop: 14 }}
      >
        ＋ Add a chore
      </button>
      {adding && (
        <div
          className="card fade-up"
          style={{
            marginTop: 12,
            padding: 14,
            display: "flex",
            flexWrap: "wrap",
            gap: 8,
          }}
        >
          {addable.map((t) => (
            <button
              key={t.id}
              onClick={() => {
                onToggle(child.id, today, t.id);
                setAdding(false);
              }}
              className="chip"
              style={{ cursor: "pointer", background: "var(--surface-2)", fontSize: 13.5 }}
            >
              <span>{t.emoji}</span> {t.title}
            </button>
          ))}
          {addable.length === 0 && (
            <span style={{ color: "var(--muted)", fontWeight: 800, padding: 8 }}>
              Every chore is already scheduled.
            </span>
          )}
        </div>
      )}
    </div>
  );
}

/* Direction C — drag chores onto day columns */
function BoardPlanner({
  data,
  child,
  onToggle,
  ui,
}: {
  data: ScheduleResponse;
  child: ParentChild;
  onToggle: (cid: number, wd: number, tid: number) => void;
  ui: ReturnType<typeof useUI>;
}) {
  const stack = ui.narrow;
  const th = themeFor(child.theme);
  const [drag, setDrag] = useState<{ taskId: number; fromWd: number | null } | null>(
    null,
  );
  const [over, setOver] = useState<number | null>(null);
  const tasks = data.tasks.filter((t) => t.active);
  const byId = useMemo(
    () => Object.fromEntries(data.tasks.map((t) => [t.id, t])),
    [data.tasks],
  );

  function dayTasks(wd: number): number[] {
    return data.rules
      .filter((r) => r.childId === child.id && r.weekday === wd)
      .map((r) => r.taskId);
  }

  function onDropDay(wd: number) {
    if (!drag) return;
    if (drag.fromWd != null && drag.fromWd !== wd) {
      onToggle(child.id, drag.fromWd, drag.taskId);
    }
    if (!hasRule(data.rules, child.id, wd, drag.taskId)) {
      onToggle(child.id, wd, drag.taskId);
    }
    setDrag(null);
    setOver(null);
  }

  const tray = (
    <div
      className="card"
      style={{ padding: 14, ...(stack ? {} : { position: "sticky", top: 0 }) }}
    >
      <div
        style={{
          fontWeight: 800,
          fontSize: 13,
          color: "var(--muted)",
          textTransform: "uppercase",
          letterSpacing: ".05em",
          marginBottom: 10,
        }}
      >
        Chore tray
      </div>
      <div
        style={{
          display: "flex",
          flexDirection: stack ? "row" : "column",
          gap: 8,
          overflowX: stack ? "auto" : "visible",
          paddingBottom: stack ? 4 : 0,
        }}
      >
        {tasks.map((t) => (
          <div
            key={t.id}
            draggable
            onDragStart={() => setDrag({ taskId: t.id, fromWd: null })}
            onDragEnd={() => {
              setDrag(null);
              setOver(null);
            }}
            style={{
              display: "flex",
              alignItems: "center",
              gap: 9,
              padding: "8px 10px",
              borderRadius: 12,
              flex: "none",
              border: "1px solid var(--line)",
              background: "var(--surface-2)",
              cursor: "grab",
              fontWeight: 800,
              fontSize: 13.5,
            }}
          >
            <span style={{ fontSize: 18 }}>{t.emoji}</span>
            <span
              style={{
                whiteSpace: "nowrap",
                overflow: "hidden",
                textOverflow: "ellipsis",
              }}
            >
              {t.title}
            </span>
          </div>
        ))}
      </div>
      <p
        style={{
          fontSize: 12,
          fontWeight: 800,
          color: "var(--muted)",
          marginTop: 12,
          lineHeight: 1.4,
        }}
      >
        {ui.mobile
          ? "Tap the ✕ to remove a chore from a day. On a computer you can drag chores between days."
          : "Drag a chore onto a day. Drag between days to move it."}
      </p>
    </div>
  );

  const columns = (
    <div style={{ overflowX: "auto", paddingBottom: 6 }}>
      <div
        style={{
          display: "grid",
          gridTemplateColumns: stack ? "repeat(7, 148px)" : "repeat(7,1fr)",
          gap: 8,
          minWidth: stack ? "max-content" : "auto",
        }}
      >
        {DOW.map((d, wd) => {
          const ids = dayTasks(wd);
          const isOver = over === wd;
          return (
            <div
              key={wd}
              onDragOver={(e) => {
                e.preventDefault();
                setOver(wd);
              }}
              onDragLeave={() => setOver((o) => (o === wd ? null : o))}
              onDrop={() => onDropDay(wd)}
              style={{
                borderRadius: 14,
                border: "2px dashed " + (isOver ? th.color : "var(--line)"),
                background: isOver ? th.soft : "var(--surface-2)",
                minHeight: 300,
                padding: 8,
                transition: "all .14s",
              }}
            >
              <div
                style={{
                  textAlign: "center",
                  fontWeight: 800,
                  fontSize: 12.5,
                  color: "var(--ink-2)",
                  padding: "4px 0 8px",
                }}
              >
                {d}
                <div style={{ fontSize: 10.5, color: "var(--muted)", marginTop: 2 }}>
                  {ids.length}
                </div>
              </div>
              <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
                {ids.map((id) => {
                  const t = byId[id];
                  if (!t) return null;
                  return (
                    <div
                      key={id}
                      draggable
                      onDragStart={() => setDrag({ taskId: id, fromWd: wd })}
                      onDragEnd={() => {
                        setDrag(null);
                        setOver(null);
                      }}
                      style={{
                        display: "flex",
                        alignItems: "center",
                        gap: 6,
                        padding: "7px 8px",
                        borderRadius: 10,
                        background: "var(--surface)",
                        border: "1px solid " + th.soft2,
                        cursor: "grab",
                        fontWeight: 800,
                        fontSize: 12,
                        boxShadow: "var(--sh-sm)",
                      }}
                    >
                      <span style={{ fontSize: 15 }}>{t.emoji}</span>
                      <span
                        style={{
                          flex: 1,
                          minWidth: 0,
                          whiteSpace: "nowrap",
                          overflow: "hidden",
                          textOverflow: "ellipsis",
                        }}
                      >
                        {t.title}
                      </span>
                      <button
                        onClick={() => onToggle(child.id, wd, id)}
                        style={{
                          border: 0,
                          background: "transparent",
                          color: "var(--muted)",
                          cursor: "pointer",
                          padding: 2,
                          display: "flex",
                        }}
                      >
                        <X size={12} />
                      </button>
                    </div>
                  );
                })}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );

  if (stack) {
    return (
      <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
        {tray}
        {columns}
      </div>
    );
  }
  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "200px 1fr",
        gap: 16,
        alignItems: "start",
      }}
    >
      {tray}
      {columns}
    </div>
  );
}

/* ---------------- Kids manager ---------------- */
const THEME_KEYS = Object.keys(THEMES);

type KidDraft = {
  name: string;
  initial: string;
  age: number;
  theme: string;
  openingPoints: number;
};

function ThemePicker({
  value,
  onChange,
}: {
  value: string;
  onChange: (theme: string) => void;
}) {
  return (
    <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
      {THEME_KEYS.map((key) => {
        const th = themeFor(key);
        const on = value === key;
        return (
          <button
            key={key}
            type="button"
            onClick={() => onChange(key)}
            title={key}
            aria-label={key}
            style={{
              width: 30,
              height: 30,
              borderRadius: "50%",
              background: th.color,
              cursor: "pointer",
              border: on ? "3px solid var(--ink)" : "3px solid transparent",
              boxShadow: "0 0 0 1.5px var(--line-2)",
            }}
          />
        );
      })}
    </div>
  );
}

function KidFields({
  draft,
  onChange,
}: {
  draft: KidDraft;
  onChange: (patch: Partial<KidDraft>) => void;
}) {
  return (
    <>
      <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
        <label style={fieldLabel}>
          Initial
          <input
            value={draft.initial}
            onChange={(e) => onChange({ initial: e.target.value })}
            maxLength={1}
            style={{ ...inputStyle, width: 64, textAlign: "center" }}
          />
        </label>
        <label style={{ ...fieldLabel, flex: 1, minWidth: 140 }}>
          Name
          <input
            value={draft.name}
            onChange={(e) => onChange({ name: e.target.value })}
            placeholder="Alex"
            style={inputStyle}
            autoFocus
          />
        </label>
        <label style={fieldLabel}>
          Age
          <input
            type="number"
            min={0}
            value={draft.age}
            onChange={(e) => onChange({ age: Number(e.target.value) })}
            style={{ ...inputStyle, width: 76 }}
          />
        </label>
      </div>
      <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "flex-end" }}>
        <label style={fieldLabel}>
          Starting points
          <input
            type="number"
            min={0}
            value={draft.openingPoints}
            onChange={(e) => onChange({ openingPoints: Number(e.target.value) })}
            style={{ ...inputStyle, width: 120 }}
          />
        </label>
        <label style={fieldLabel}>
          Color
          <ThemePicker value={draft.theme} onChange={(theme) => onChange({ theme })} />
        </label>
      </div>
    </>
  );
}

function KidsManager({ ui }: { ui: ReturnType<typeof useUI> }) {
  const [items, setItems] = useState<ParentChild[] | null>(null);
  const [adding, setAdding] = useState(false);
  const [draft, setDraft] = useState<KidDraft>({
    name: "",
    initial: "",
    age: 0,
    theme: THEME_KEYS[0],
    openingPoints: 0,
  });
  const [editingId, setEditingId] = useState<number | null>(null);
  const [editDraft, setEditDraft] = useState<KidDraft | null>(null);
  const [saving, setSaving] = useState(false);
  const cols = ui.mobile ? 1 : ui.narrow ? 2 : 3;

  useEffect(() => {
    let alive = true;
    api
      .childrenList()
      .then((d) => alive && setItems(d))
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, []);

  if (!items) return <Spinner label="Loading kids…" />;

  function startEdit(c: ParentChild) {
    setEditingId(c.id);
    setEditDraft({
      name: c.name,
      initial: c.initial,
      age: c.age,
      theme: c.theme,
      openingPoints: c.openingPoints,
    });
  }

  async function saveEdit(e: FormEvent) {
    e.preventDefault();
    if (editingId == null || !editDraft) return;
    const name = editDraft.name.trim();
    if (!name || saving) return;
    setSaving(true);
    try {
      const updated = await api.childUpdate(editingId, {
        name,
        initial: editDraft.initial.trim(),
        age: Math.max(0, editDraft.age),
        theme: editDraft.theme,
        openingPoints: Math.max(0, editDraft.openingPoints),
      });
      setItems((prev) =>
        prev ? prev.map((x) => (x.id === updated.id ? updated : x)) : prev,
      );
      setEditingId(null);
      setEditDraft(null);
    } catch {
      /* leave the edit form open for retry */
    } finally {
      setSaving(false);
    }
  }

  async function remove(c: ParentChild) {
    if (
      !window.confirm(
        `Remove ${c.name}? This deletes their schedule, history, and points.`,
      )
    )
      return;
    const prev = items;
    setItems((p) => (p ? p.filter((x) => x.id !== c.id) : p));
    try {
      await api.childDelete(c.id);
    } catch {
      setItems(prev);
    }
  }

  async function addKid(e: FormEvent) {
    e.preventDefault();
    const name = draft.name.trim();
    if (!name || saving) return;
    setSaving(true);
    try {
      const created = await api.childCreate({
        name,
        initial: draft.initial.trim(),
        age: Math.max(0, draft.age),
        theme: draft.theme,
        openingPoints: Math.max(0, draft.openingPoints),
      });
      setItems((prev) => (prev ? [...prev, created] : [created]));
      setDraft({
        name: "",
        initial: "",
        age: 0,
        theme: THEME_KEYS[0],
        openingPoints: 0,
      });
      setAdding(false);
    } catch {
      /* leave the form open for retry */
    } finally {
      setSaving(false);
    }
  }

  return (
    <div>
      <div style={{ marginBottom: 16 }}>
        <h2 style={{ fontSize: 22 }}>Kids</h2>
        <p
          style={{
            fontWeight: 800,
            color: "var(--muted)",
            margin: "4px 0 0",
            fontSize: 14,
          }}
        >
          Add a child, pick their color, and set a starting points balance
        </p>
      </div>
      <div
        style={{
          display: "grid",
          gridTemplateColumns: `repeat(${cols},1fr)`,
          gap: 14,
        }}
      >
        {items.map((c) =>
          editingId === c.id && editDraft ? (
            <form
              key={c.id}
              onSubmit={saveEdit}
              className="card"
              style={{ padding: 16, display: "flex", flexDirection: "column", gap: 12 }}
            >
              <KidFields
                draft={editDraft}
                onChange={(patch) =>
                  setEditDraft((d) => (d ? { ...d, ...patch } : d))
                }
              />
              <div style={{ display: "flex", gap: 8 }}>
                <button
                  type="submit"
                  className="btn"
                  disabled={!editDraft.name.trim() || saving}
                  style={{ flex: 1, background: "var(--grape)", color: "white" }}
                >
                  {saving ? "Saving…" : "Save"}
                </button>
                <button
                  type="button"
                  className="btn ghost"
                  onClick={() => {
                    setEditingId(null);
                    setEditDraft(null);
                  }}
                >
                  Cancel
                </button>
              </div>
            </form>
          ) : (
            <KidCard
              key={c.id}
              child={c}
              onEdit={() => startEdit(c)}
              onRemove={() => remove(c)}
            />
          ),
        )}
        {items.length === 0 && (
          <div
            className="card"
            style={{
              padding: 30,
              textAlign: "center",
              color: "var(--muted)",
              fontWeight: 800,
            }}
          >
            No kids yet — add one below.
          </div>
        )}
      </div>
      <button
        onClick={() => setAdding((a) => !a)}
        className="btn ghost"
        style={{ marginTop: 16 }}
      >
        ＋ Add kid
      </button>
      {adding && (
        <form
          onSubmit={addKid}
          className="card fade-up"
          style={{
            marginTop: 12,
            padding: 16,
            display: "flex",
            flexDirection: "column",
            gap: 12,
            maxWidth: 560,
          }}
        >
          <KidFields
            draft={draft}
            onChange={(patch) => setDraft((d) => ({ ...d, ...patch }))}
          />
          <button
            type="submit"
            className="btn"
            disabled={!draft.name.trim() || saving}
            style={{ alignSelf: "flex-start", background: "var(--grape)", color: "white" }}
          >
            {saving ? "Adding…" : "Add kid"}
          </button>
        </form>
      )}
    </div>
  );
}

function KidCard({
  child,
  onEdit,
  onRemove,
}: {
  child: ParentChild;
  onEdit: () => void;
  onRemove: () => void;
}) {
  const th = themeFor(child.theme);
  return (
    <div
      className="card"
      style={{
        padding: 16,
        display: "flex",
        alignItems: "center",
        gap: 13,
        position: "relative",
      }}
    >
      <button
        onClick={onEdit}
        title={`Edit ${child.name}`}
        aria-label={`Edit ${child.name}`}
        style={{ ...cornerBtn, right: 38 }}
      >
        <Pencil size={11} />
      </button>
      <button
        onClick={onRemove}
        title={`Remove ${child.name}`}
        aria-label={`Remove ${child.name}`}
        style={{ ...cornerBtn, right: 8 }}
      >
        <X size={11} />
      </button>
      <Avatar
        child={{ initial: child.initial, color: th.color, soft: th.soft, soft2: th.soft2 }}
        size={48}
      />
      <div style={{ flex: 1, minWidth: 0 }}>
        <div style={{ fontWeight: 800, fontSize: 15.5 }}>{child.name}</div>
        <div style={{ fontSize: 12.5, fontWeight: 800, color: "var(--muted)", marginTop: 4 }}>
          {child.age > 0 ? `Age ${child.age} · ` : ""}
          {child.openingPoints} starting pts
        </div>
      </div>
    </div>
  );
}

/* ---------------- Catalog manager ---------------- */
function CatalogManager({ ui }: { ui: ReturnType<typeof useUI> }) {
  const [items, setItems] = useState<CatalogTask[] | null>(null);
  const [adding, setAdding] = useState(false);
  const [title, setTitle] = useState("");
  const [emoji, setEmoji] = useState("✅");
  const [points, setPointsField] = useState(5);
  const [saving, setSaving] = useState(false);
  const [editing, setEditing] = useState<{
    id: number;
    title: string;
    emoji: string;
    points: number;
  } | null>(null);
  const [savingEdit, setSavingEdit] = useState(false);
  const cols = ui.mobile ? 1 : ui.narrow ? 2 : 3;

  useEffect(() => {
    let alive = true;
    api
      .catalogList()
      .then((d) => alive && setItems(d))
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, []);

  if (!items) return <Spinner label="Loading catalog…" />;

  async function setPoints(t: CatalogTask, delta: number) {
    const points = Math.max(0, t.points + delta);
    setItems((prev) =>
      prev ? prev.map((x) => (x.id === t.id ? { ...x, points } : x)) : prev,
    );
    try {
      await api.catalogUpdate(t.id, {
        title: t.title,
        emoji: t.emoji,
        points,
        active: t.active,
      });
    } catch {
      // revert on failure
      setItems((prev) =>
        prev ? prev.map((x) => (x.id === t.id ? { ...x, points: t.points } : x)) : prev,
      );
    }
  }

  async function remove(t: CatalogTask) {
    if (
      !window.confirm(`Remove "${t.title}"? This unschedules it for everyone.`)
    )
      return;
    const prev = items;
    setItems((p) => (p ? p.filter((x) => x.id !== t.id) : p));
    try {
      await api.catalogDelete(t.id);
    } catch {
      setItems(prev); // restore on failure
    }
  }

  async function saveEdit(e: FormEvent) {
    e.preventDefault();
    if (!editing) return;
    const title = editing.title.trim();
    if (!title || savingEdit) return;
    const emoji = editing.emoji.trim() || "✅";
    const points = Math.max(0, editing.points);
    const original = items?.find((x) => x.id === editing.id);
    setItems((prev) =>
      prev
        ? prev.map((x) => (x.id === editing.id ? { ...x, title, emoji, points } : x))
        : prev,
    );
    setSavingEdit(true);
    try {
      await api.catalogUpdate(editing.id, {
        title,
        emoji,
        points,
        active: original?.active ?? true,
      });
      setEditing(null);
    } catch {
      if (original)
        setItems((prev) =>
          prev ? prev.map((x) => (x.id === original.id ? original : x)) : prev,
        );
    } finally {
      setSavingEdit(false);
    }
  }

  async function addChore(e: FormEvent) {
    e.preventDefault();
    const t = title.trim();
    if (!t || saving) return;
    setSaving(true);
    try {
      const created = await api.catalogCreate({
        title: t,
        emoji: emoji.trim() || "✅",
        points: Math.max(0, points),
      });
      setItems((prev) => (prev ? [...prev, created] : [created]));
      setTitle("");
      setEmoji("✅");
      setPointsField(5);
      setAdding(false);
    } catch {
      // leave the form open so the parent can retry
    } finally {
      setSaving(false);
    }
  }

  return (
    <div>
      <div style={{ marginBottom: 16 }}>
        <h2 style={{ fontSize: 22 }}>Chore catalog</h2>
        <p
          style={{
            fontWeight: 800,
            color: "var(--muted)",
            margin: "4px 0 0",
            fontSize: 14,
          }}
        >
          Reusable chores you can schedule on any day
        </p>
      </div>
      <div
        style={{
          display: "grid",
          gridTemplateColumns: `repeat(${cols},1fr)`,
          gap: 14,
        }}
      >
        {items
          .filter((t) => t.active)
          .map((t) =>
            editing?.id === t.id ? (
              <form
                key={t.id}
                onSubmit={saveEdit}
                className="card"
                style={{
                  padding: 16,
                  display: "flex",
                  flexWrap: "wrap",
                  alignItems: "flex-end",
                  gap: 12,
                }}
              >
                <label style={fieldLabel}>
                  Emoji
                  <input
                    value={editing.emoji}
                    onChange={(e) =>
                      setEditing((ed) => (ed ? { ...ed, emoji: e.target.value } : ed))
                    }
                    style={{ ...inputStyle, width: 64, textAlign: "center" }}
                  />
                </label>
                <label style={{ ...fieldLabel, flex: 1, minWidth: 140 }}>
                  Title
                  <input
                    value={editing.title}
                    onChange={(e) =>
                      setEditing((ed) => (ed ? { ...ed, title: e.target.value } : ed))
                    }
                    style={inputStyle}
                    autoFocus
                  />
                </label>
                <label style={fieldLabel}>
                  Points
                  <input
                    type="number"
                    min={0}
                    value={editing.points}
                    onChange={(e) =>
                      setEditing((ed) =>
                        ed ? { ...ed, points: Number(e.target.value) } : ed,
                      )
                    }
                    style={{ ...inputStyle, width: 84 }}
                  />
                </label>
                <div style={{ display: "flex", gap: 8 }}>
                  <button
                    type="submit"
                    className="btn"
                    disabled={!editing.title.trim() || savingEdit}
                    style={{ background: "var(--grape)", color: "white" }}
                  >
                    {savingEdit ? "Saving…" : "Save"}
                  </button>
                  <button
                    type="button"
                    className="btn ghost"
                    onClick={() => setEditing(null)}
                  >
                    Cancel
                  </button>
                </div>
              </form>
            ) : (
              <div
                key={t.id}
                className="card"
                style={{
                  padding: 16,
                  display: "flex",
                  alignItems: "center",
                  gap: 13,
                  position: "relative",
                }}
              >
                <button
                  onClick={() =>
                    setEditing({
                      id: t.id,
                      title: t.title,
                      emoji: t.emoji,
                      points: t.points,
                    })
                  }
                  title={`Edit "${t.title}"`}
                  aria-label={`Edit ${t.title}`}
                  style={{ ...cornerBtn, right: 38 }}
                >
                  <Pencil size={11} />
                </button>
                <button
                  onClick={() => remove(t)}
                  title={`Remove "${t.title}"`}
                  aria-label={`Remove ${t.title}`}
                  style={{ ...cornerBtn, right: 8 }}
                >
                  <X size={11} />
                </button>
                <Glyph emoji={t.emoji} size={48} radius={15} />
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ fontWeight: 800, fontSize: 15.5 }}>{t.title}</div>
                  <div
                    style={{
                      display: "flex",
                      alignItems: "center",
                      gap: 8,
                      marginTop: 7,
                    }}
                  >
                    <button onClick={() => setPoints(t, -5)} className="step">
                      −
                    </button>
                    <span
                      style={{
                        fontWeight: 800,
                        fontSize: 13.5,
                        minWidth: 54,
                        textAlign: "center",
                      }}
                    >
                      {t.points} pts
                    </span>
                    <button onClick={() => setPoints(t, +5)} className="step">
                      ＋
                    </button>
                  </div>
                </div>
              </div>
            ),
          )}
      </div>
      <button
        onClick={() => setAdding((a) => !a)}
        className="btn ghost"
        style={{ marginTop: 16 }}
      >
        ＋ Add chore
      </button>
      {adding && (
        <form
          onSubmit={addChore}
          className="card fade-up"
          style={{
            marginTop: 12,
            padding: 16,
            display: "flex",
            flexWrap: "wrap",
            alignItems: "flex-end",
            gap: 12,
            maxWidth: 560,
          }}
        >
          <label style={fieldLabel}>
            Emoji
            <input
              value={emoji}
              onChange={(e) => setEmoji(e.target.value)}
              style={{ ...inputStyle, width: 64, textAlign: "center" }}
            />
          </label>
          <label style={{ ...fieldLabel, flex: 1, minWidth: 160 }}>
            Title
            <input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Make the bed"
              style={inputStyle}
              autoFocus
            />
          </label>
          <label style={fieldLabel}>
            Points
            <input
              type="number"
              min={0}
              value={points}
              onChange={(e) => setPointsField(Number(e.target.value))}
              style={{ ...inputStyle, width: 88 }}
            />
          </label>
          <button
            type="submit"
            className="btn"
            disabled={!title.trim() || saving}
            style={{ background: "var(--grape)", color: "white" }}
          >
            {saving ? "Adding…" : "Add"}
          </button>
        </form>
      )}
    </div>
  );
}

/* ---------------- Rewards manager ---------------- */
const REWARD_TAGS = ["screen", "social", "treat", "time"] as const;

function RewardsManager({ ui }: { ui: ReturnType<typeof useUI> }) {
  const [items, setItems] = useState<ParentReward[] | null>(null);
  const [adding, setAdding] = useState(false);
  const [title, setTitle] = useState("");
  const [emoji, setEmoji] = useState("🎁");
  const [cost, setCostField] = useState(50);
  const [tag, setTag] = useState<string>("screen");
  const [saving, setSaving] = useState(false);
  const [editing, setEditing] = useState<{
    id: number;
    title: string;
    emoji: string;
    cost: number;
    tag: string;
  } | null>(null);
  const [savingEdit, setSavingEdit] = useState(false);
  const cols = ui.mobile ? 2 : ui.narrow ? 3 : 4;
  const tagColor: Record<string, string> = {
    screen: "var(--teal-soft)",
    social: "var(--coral-soft)",
    treat: "var(--warn-soft)",
    time: "var(--grape-soft)",
  };

  useEffect(() => {
    let alive = true;
    api
      .rewardsList()
      .then((d) => alive && setItems(d))
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, []);

  if (!items) return <Spinner label="Loading rewards…" />;

  async function setCost(rw: ParentReward, delta: number) {
    const cost = Math.max(0, rw.cost + delta);
    setItems((prev) =>
      prev ? prev.map((x) => (x.id === rw.id ? { ...x, cost } : x)) : prev,
    );
    try {
      await api.rewardUpdate(rw.id, {
        title: rw.title,
        emoji: rw.emoji,
        cost,
        tag: rw.tag,
        active: rw.active,
      });
    } catch {
      setItems((prev) =>
        prev ? prev.map((x) => (x.id === rw.id ? { ...x, cost: rw.cost } : x)) : prev,
      );
    }
  }

  async function remove(rw: ParentReward) {
    if (!window.confirm(`Remove "${rw.title}"?`)) return;
    const prev = items;
    setItems((p) => (p ? p.filter((x) => x.id !== rw.id) : p));
    try {
      await api.rewardDelete(rw.id);
    } catch {
      setItems(prev); // restore on failure
    }
  }

  async function saveEdit(e: FormEvent) {
    e.preventDefault();
    if (!editing) return;
    const title = editing.title.trim();
    if (!title || savingEdit) return;
    const emoji = editing.emoji.trim() || "🎁";
    const cost = Math.max(0, editing.cost);
    const original = items?.find((x) => x.id === editing.id);
    setItems((prev) =>
      prev
        ? prev.map((x) =>
            x.id === editing.id ? { ...x, title, emoji, cost, tag: editing.tag } : x,
          )
        : prev,
    );
    setSavingEdit(true);
    try {
      await api.rewardUpdate(editing.id, {
        title,
        emoji,
        cost,
        tag: editing.tag,
        active: original?.active ?? true,
      });
      setEditing(null);
    } catch {
      if (original)
        setItems((prev) =>
          prev ? prev.map((x) => (x.id === original.id ? original : x)) : prev,
        );
    } finally {
      setSavingEdit(false);
    }
  }

  async function addReward(e: FormEvent) {
    e.preventDefault();
    const t = title.trim();
    if (!t || saving) return;
    setSaving(true);
    try {
      const created = await api.rewardCreate({
        title: t,
        emoji: emoji.trim() || "🎁",
        cost: Math.max(0, cost),
        tag,
      });
      setItems((prev) => (prev ? [...prev, created] : [created]));
      setTitle("");
      setEmoji("🎁");
      setCostField(50);
      setTag("screen");
      setAdding(false);
    } catch {
      // keep form open for retry
    } finally {
      setSaving(false);
    }
  }

  return (
    <div>
      <div style={{ marginBottom: 16 }}>
        <h2 style={{ fontSize: 22 }}>Rewards store</h2>
        <p
          style={{
            fontWeight: 800,
            color: "var(--muted)",
            margin: "4px 0 0",
            fontSize: 14,
          }}
        >
          What kids can trade their points for
        </p>
      </div>
      <div
        style={{
          display: "grid",
          gridTemplateColumns: `repeat(${cols},1fr)`,
          gap: 14,
        }}
      >
        {items
          .filter((rw) => rw.active)
          .map((rw) =>
            editing?.id === rw.id ? (
              <form
                key={rw.id}
                onSubmit={saveEdit}
                className="card"
                style={{
                  padding: 16,
                  display: "flex",
                  flexDirection: "column",
                  gap: 10,
                }}
              >
                <div style={{ display: "flex", gap: 10, alignItems: "flex-end" }}>
                  <label style={fieldLabel}>
                    Emoji
                    <input
                      value={editing.emoji}
                      onChange={(e) =>
                        setEditing((ed) => (ed ? { ...ed, emoji: e.target.value } : ed))
                      }
                      style={{ ...inputStyle, width: 56, textAlign: "center" }}
                    />
                  </label>
                  <label style={{ ...fieldLabel, flex: 1, minWidth: 0 }}>
                    Title
                    <input
                      value={editing.title}
                      onChange={(e) =>
                        setEditing((ed) => (ed ? { ...ed, title: e.target.value } : ed))
                      }
                      style={inputStyle}
                      autoFocus
                    />
                  </label>
                </div>
                <div style={{ display: "flex", gap: 10, alignItems: "flex-end" }}>
                  <label style={fieldLabel}>
                    Cost
                    <input
                      type="number"
                      min={0}
                      value={editing.cost}
                      onChange={(e) =>
                        setEditing((ed) =>
                          ed ? { ...ed, cost: Number(e.target.value) } : ed,
                        )
                      }
                      style={{ ...inputStyle, width: 80 }}
                    />
                  </label>
                  <label style={{ ...fieldLabel, flex: 1, minWidth: 0 }}>
                    Tag
                    <select
                      value={editing.tag}
                      onChange={(e) =>
                        setEditing((ed) => (ed ? { ...ed, tag: e.target.value } : ed))
                      }
                      style={inputStyle}
                    >
                      {REWARD_TAGS.map((tg) => (
                        <option key={tg} value={tg}>
                          {tg}
                        </option>
                      ))}
                    </select>
                  </label>
                </div>
                <div style={{ display: "flex", gap: 8 }}>
                  <button
                    type="submit"
                    className="btn"
                    disabled={!editing.title.trim() || savingEdit}
                    style={{ flex: 1, background: "var(--grape)", color: "white" }}
                  >
                    {savingEdit ? "Saving…" : "Save"}
                  </button>
                  <button
                    type="button"
                    className="btn ghost"
                    onClick={() => setEditing(null)}
                  >
                    Cancel
                  </button>
                </div>
              </form>
            ) : (
              <div
                key={rw.id}
                className="card"
                style={{
                  padding: 16,
                  textAlign: "center",
                  display: "flex",
                  flexDirection: "column",
                  alignItems: "center",
                  gap: 10,
                  position: "relative",
                }}
              >
                <button
                  onClick={() =>
                    setEditing({
                      id: rw.id,
                      title: rw.title,
                      emoji: rw.emoji,
                      cost: rw.cost,
                      tag: rw.tag,
                    })
                  }
                  title={`Edit "${rw.title}"`}
                  aria-label={`Edit ${rw.title}`}
                  style={{ ...cornerBtn, left: 8 }}
                >
                  <Pencil size={11} />
                </button>
                <button
                  onClick={() => remove(rw)}
                  title={`Remove "${rw.title}"`}
                  aria-label={`Remove ${rw.title}`}
                  style={{ ...cornerBtn, right: 8 }}
                >
                  <X size={11} />
                </button>
                <Glyph
                  emoji={rw.emoji}
                  size={52}
                  radius={17}
                  bg={tagColor[rw.tag] || "var(--surface-2)"}
                />
                <div
                  style={{
                    fontWeight: 800,
                    fontSize: 14.5,
                    minHeight: 38,
                    display: "flex",
                    alignItems: "center",
                  }}
                >
                  {rw.title}
                </div>
                <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                  <button onClick={() => setCost(rw, -10)} className="step">
                    −
                  </button>
                  <span
                    style={{
                      display: "flex",
                      alignItems: "center",
                      gap: 5,
                      fontWeight: 800,
                      fontSize: 14,
                    }}
                  >
                    <Coin size={16} />
                    {rw.cost}
                  </span>
                  <button onClick={() => setCost(rw, +10)} className="step">
                    ＋
                  </button>
                </div>
              </div>
            ),
          )}
      </div>
      <button
        onClick={() => setAdding((a) => !a)}
        className="btn ghost"
        style={{ marginTop: 16 }}
      >
        ＋ Add reward
      </button>
      {adding && (
        <form
          onSubmit={addReward}
          className="card fade-up"
          style={{
            marginTop: 12,
            padding: 16,
            display: "flex",
            flexWrap: "wrap",
            alignItems: "flex-end",
            gap: 12,
            maxWidth: 640,
          }}
        >
          <label style={fieldLabel}>
            Emoji
            <input
              value={emoji}
              onChange={(e) => setEmoji(e.target.value)}
              style={{ ...inputStyle, width: 64, textAlign: "center" }}
            />
          </label>
          <label style={{ ...fieldLabel, flex: 1, minWidth: 150 }}>
            Title
            <input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Movie night"
              style={inputStyle}
              autoFocus
            />
          </label>
          <label style={fieldLabel}>
            Cost
            <input
              type="number"
              min={0}
              value={cost}
              onChange={(e) => setCostField(Number(e.target.value))}
              style={{ ...inputStyle, width: 88 }}
            />
          </label>
          <label style={fieldLabel}>
            Tag
            <select
              value={tag}
              onChange={(e) => setTag(e.target.value)}
              style={{ ...inputStyle, width: 120 }}
            >
              {REWARD_TAGS.map((tg) => (
                <option key={tg} value={tg}>
                  {tg}
                </option>
              ))}
            </select>
          </label>
          <button
            type="submit"
            className="btn"
            disabled={!title.trim() || saving}
            style={{ background: "var(--grape)", color: "white" }}
          >
            {saving ? "Adding…" : "Add"}
          </button>
        </form>
      )}
    </div>
  );
}
