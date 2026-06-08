// Types mirror the Go API DTOs (internal/api/children.go, parent.go).

export type ChildSlug = "sam" | "alex";

export interface ChildProfile {
  id: number;
  slug: string;
  name: string;
  initial: string;
  age: number;
  theme: string;
  balance: number;
}

export interface TodayTask {
  assignmentId: number;
  title: string;
  emoji: string;
  points: number;
  completed: boolean;
}

export interface TodaySummary {
  date: string;
  child: Omit<ChildProfile, "balance"> & { balance?: number };
  balance: number;
  doneCount: number;
  total: number;
  earnedToday: number;
  allDone: boolean;
  tasks: TodayTask[];
}

/** Raw per-day status as returned by the API. */
export type ApiDayStatus = "neutral" | "red" | "yellow" | "green";

export interface CalendarDay {
  date: string; // YYYY-MM-DD
  status: ApiDayStatus;
  done: number;
  total: number;
}

export interface CalendarResponse {
  month: string; // YYYY-MM
  days: CalendarDay[];
}

export interface CalendarDayTask {
  title: string;
  emoji: string;
  completed: boolean;
}

export interface CalendarDayDetail {
  date: string;
  status: ApiDayStatus;
  done: number;
  total: number;
  tasks: CalendarDayTask[];
}

export interface Reward {
  id: number;
  slug: string;
  title: string;
  emoji: string;
  cost: number;
  tag: string;
  affordable: boolean;
}

export interface RewardsResponse {
  balance: number;
  rewards: Reward[];
}

// ---- Parent ----

export interface ScheduleRule {
  childId: number;
  taskId: number;
  weekday: number; // 0..6 (Sun..Sat)
}

export interface ParentChild {
  id: number;
  slug: string;
  name: string;
  initial: string;
  age: number;
  theme: string;
  openingPoints: number;
}

export interface CatalogTask {
  id: number;
  slug: string;
  title: string;
  emoji: string;
  points: number;
  active: boolean;
  sort: number;
}

export interface ParentReward {
  id: number;
  slug: string;
  title: string;
  emoji: string;
  cost: number;
  tag: string;
  active: boolean;
  sort: number;
}

export interface ScheduleResponse {
  rules: ScheduleRule[];
  children: ParentChild[];
  tasks: CatalogTask[];
}

/** Design DayBadge status, mapped from the API's color status. */
export type BadgeStatus = "ok" | "warn" | "miss" | "none";
