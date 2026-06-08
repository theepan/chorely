import { describe, it, expect, vi, afterEach } from "vitest";
import { api, badgeStatus } from "./api";
import { rulesToSchedule } from "./ParentApp";
import type { ScheduleRule } from "./types";

function mockJson(body: unknown) {
  return vi.fn().mockResolvedValue({
    ok: true,
    status: 200,
    text: () => Promise.resolve(JSON.stringify(body)),
  } as Response);
}

describe("list-shape unwrapping", () => {
  afterEach(() => vi.restoreAllMocks());

  it("catalogList unwraps the .tasks array", async () => {
    const tasks = [{ id: 1, slug: "a", title: "A", emoji: "✅", points: 5, active: true, sort: 0 }];
    vi.stubGlobal("fetch", mockJson({ tasks }));
    await expect(api.catalogList()).resolves.toEqual(tasks);
  });

  it("rewardsList unwraps the .rewards array", async () => {
    const rewards = [{ id: 1, slug: "r", title: "R", emoji: "🎁", cost: 50, tag: "screen", active: true, sort: 0 }];
    vi.stubGlobal("fetch", mockJson({ rewards }));
    await expect(api.rewardsList()).resolves.toEqual(rewards);
  });
});

describe("badgeStatus", () => {
  it("maps API color statuses to DayBadge statuses", () => {
    expect(badgeStatus("green")).toBe("ok");
    expect(badgeStatus("yellow")).toBe("warn");
    expect(badgeStatus("red")).toBe("miss");
    expect(badgeStatus("neutral")).toBe("none");
  });
});

describe("rulesToSchedule", () => {
  it("groups flat rules by child then weekday", () => {
    const rules: ScheduleRule[] = [
      { childId: 1, taskId: 10, weekday: 1 },
      { childId: 1, taskId: 11, weekday: 1 },
      { childId: 1, taskId: 10, weekday: 3 },
      { childId: 2, taskId: 20, weekday: 0 },
    ];
    const s = rulesToSchedule(rules);
    expect(s[1][1]).toEqual([10, 11]);
    expect(s[1][3]).toEqual([10]);
    expect(s[2][0]).toEqual([20]);
    // unscheduled weekdays are absent
    expect(s[1][2]).toBeUndefined();
  });

  it("returns an empty object for no rules", () => {
    expect(rulesToSchedule([])).toEqual({});
  });
});
