import type {
  ChildProfile,
  TodaySummary,
  CalendarResponse,
  CalendarDayDetail,
  RewardsResponse,
  ScheduleResponse,
  ScheduleRule,
  CatalogTask,
  ParentChild,
  ParentReward,
  BadgeStatus,
  ApiDayStatus,
} from "./types";

/** Error carrying the HTTP status so callers can special-case (e.g. 401, 402). */
export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
    this.name = "ApiError";
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    credentials: "include",
    headers:
      init?.body != null ? { "Content-Type": "application/json" } : undefined,
    ...init,
  });
  if (!res.ok) {
    let msg = res.statusText;
    try {
      const data = await res.json();
      if (data && typeof data.error === "string") msg = data.error;
    } catch {
      /* non-JSON error body */
    }
    throw new ApiError(res.status, msg);
  }
  // Some endpoints (logout) return no body.
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

const json = (body: unknown): RequestInit => ({
  method: "POST",
  body: JSON.stringify(body),
});

// ---------- Children (open) ----------

export const api = {
  child(slug: string) {
    return request<ChildProfile>(`/api/children/${slug}`);
  },
  today(slug: string) {
    return request<TodaySummary>(`/api/children/${slug}/today`);
  },
  toggleAssignment(slug: string, assignmentId: number) {
    return request<TodaySummary>(
      `/api/children/${slug}/assignments/${assignmentId}/toggle`,
      { method: "POST" },
    );
  },
  calendar(slug: string, month: string) {
    return request<CalendarResponse>(
      `/api/children/${slug}/calendar?month=${encodeURIComponent(month)}`,
    );
  },
  calendarDay(slug: string, date: string) {
    return request<CalendarDayDetail>(`/api/children/${slug}/calendar/${date}`);
  },
  rewards(slug: string) {
    return request<RewardsResponse>(`/api/children/${slug}/rewards`);
  },
  redeem(slug: string, rewardId: number) {
    return request<{ balance: number }>(
      `/api/children/${slug}/redeem`,
      json({ rewardId }),
    );
  },

  // ---------- Parent ----------

  login(pin: string) {
    return request<unknown>(`/api/parent/login`, json({ pin }));
  },
  logout() {
    return request<unknown>(`/api/parent/logout`, { method: "POST" });
  },
  schedule() {
    return request<ScheduleResponse>(`/api/parent/schedule`);
  },
  scheduleToggle(childId: number, weekday: number, taskId: number) {
    return request<{ rules: ScheduleRule[] }>(
      `/api/parent/schedule/toggle`,
      json({ childId, weekday, taskId }),
    );
  },

  childrenList() {
    return request<{ children: ParentChild[] }>(`/api/parent/children`).then(
      (d) => d.children,
    );
  },
  childCreate(body: {
    name: string;
    initial: string;
    age: number;
    theme: string;
    openingPoints: number;
    slug?: string;
  }) {
    return request<ParentChild>(`/api/parent/children`, json(body));
  },
  childUpdate(
    id: number,
    body: {
      name: string;
      initial: string;
      age: number;
      theme: string;
      openingPoints: number;
    },
  ) {
    return request<ParentChild>(`/api/parent/children/${id}`, {
      method: "PUT",
      body: JSON.stringify(body),
    });
  },
  childDelete(id: number) {
    return request<unknown>(`/api/parent/children/${id}`, { method: "DELETE" });
  },

  catalogList() {
    return request<{ tasks: CatalogTask[] }>(`/api/parent/catalog`).then(
      (d) => d.tasks,
    );
  },
  catalogCreate(body: {
    title: string;
    emoji: string;
    points: number;
    slug?: string;
  }) {
    return request<CatalogTask>(`/api/parent/catalog`, json(body));
  },
  catalogUpdate(
    id: number,
    body: { title: string; emoji: string; points: number; active: boolean },
  ) {
    return request<CatalogTask>(`/api/parent/catalog/${id}`, {
      method: "PUT",
      body: JSON.stringify(body),
    });
  },
  catalogDelete(id: number) {
    return request<unknown>(`/api/parent/catalog/${id}`, { method: "DELETE" });
  },

  rewardsList() {
    return request<{ rewards: ParentReward[] }>(`/api/parent/rewards`).then(
      (d) => d.rewards,
    );
  },
  rewardCreate(body: {
    title: string;
    emoji: string;
    cost: number;
    tag: string;
    slug?: string;
  }) {
    return request<ParentReward>(`/api/parent/rewards`, json(body));
  },
  rewardUpdate(
    id: number,
    body: {
      title: string;
      emoji: string;
      cost: number;
      tag: string;
      active: boolean;
    },
  ) {
    return request<ParentReward>(`/api/parent/rewards/${id}`, {
      method: "PUT",
      body: JSON.stringify(body),
    });
  },
  rewardDelete(id: number) {
    return request<unknown>(`/api/parent/rewards/${id}`, { method: "DELETE" });
  },
};

/**
 * Map the API's color-coded day status to the design's DayBadge status.
 *   green  -> ok   (all done)
 *   yellow -> warn (some done)
 *   red    -> miss (none done)
 *   neutral-> none (no chores / future / not applicable)
 */
export function badgeStatus(status: ApiDayStatus): BadgeStatus {
  switch (status) {
    case "green":
      return "ok";
    case "yellow":
      return "warn";
    case "red":
      return "miss";
    default:
      return "none";
  }
}
