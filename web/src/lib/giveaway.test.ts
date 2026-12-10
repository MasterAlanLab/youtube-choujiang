import { describe, expect, it } from "vitest";
import { dateInput, duration, parseDateInput } from "./time";

describe("countdown and event dates", () => {
  it("divides a countdown into fixed display units and clamps at zero", () => {
    expect(duration(86400 + 3600 + 62)).toEqual(["01", "01", "01", "02"]);
    expect(duration(-1)).toEqual(["00", "00", "00", "00"]);
  });
  it("interprets the configured event time zone", () => {
    const end = parseDateInput("2026-12-05T00:00", "Asia/Shanghai");
    expect(end).toBe(Date.parse("2026-12-04T16:00:00Z") / 1000);
    expect(dateInput(end, "Asia/Shanghai")).toBe("2026-12-05T00:00");
    expect(() =>
      parseDateInput("2026-03-08T02:30", "America/New_York"),
    ).toThrow();
  });
});
