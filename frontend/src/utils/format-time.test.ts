import { describe, expect, it } from "vitest";
import { formatDate, formatDateTime } from "./format-time";

describe("formatDate", () => {
  it("formats a calendar date", () => {
    expect(formatDate("2026-11-30")).toBe("30 Nov 2026");
  });

  it("formats a single-digit day without a leading zero", () => {
    expect(formatDate("2026-01-05")).toBe("5 Jan 2026");
  });

  it("formats February 29 in a leap year", () => {
    expect(formatDate("2028-02-29")).toBe("29 Feb 2028");
  });
});

describe("formatDateTime", () => {
  it("formats a local date and time", () => {
    expect(formatDateTime("2026-11-30T14:30:00")).toBe(
      "30 Nov 2026, 14:30",
    );
  });

  it("formats hours and minutes with leading zeros", () => {
    expect(formatDateTime("2026-01-05T08:05:00")).toBe(
      "5 Jan 2026, 08:05",
    );
  });

  it("formats a UTC timestamp in local time", () => {
    const timestamp = new Date(2026, 10, 30, 14, 30).toISOString();

    expect(formatDateTime(timestamp)).toBe("30 Nov 2026, 14:30");
  });
});