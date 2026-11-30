import { toLocalISODateString } from "@/utils/to-local-iso-date-string";
import { describe, expect, it } from "vitest";

describe("toLocalISODateString", () => {
  it("formats a local date as YYYY-MM-DD", () => {
    const date = new Date(2026, 10, 30);
    expect(toLocalISODateString(date)).toBe("2026-11-30");
  });

  it("adds leading zeros to month and day", () => {
    const date = new Date(2026, 0, 5);
    expect(toLocalISODateString(date)).toBe("2026-01-05");
  });

  it("ignores hours, minutes and seconds", () => {
    const date = new Date(2026, 10, 30, 23, 59, 59);
    expect(toLocalISODateString(date)).toBe("2026-11-30");
  });
});
