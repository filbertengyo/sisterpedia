import { describe, expect, it } from "vitest";
import { bill, errorOf, fromNoisyCents, fromNumber, fromText, toText } from "./exact";

const n = (x: number) => fromNumber(x).units;
const text = (x: bigint) => toText(x);

describe("exact reference arithmetic", () => {
  it("takes the decimal value the user typed, not its binary approximation", () => {
    expect(text(n(2500.75))).toBe("2500.75");
    expect(text(n(0.1) + n(0.2))).toBe("0.3"); // 0.1 + 0.2 = 0.30000000000000004 in floats
    expect(text(n(0.1) + n(0.2) + n(0.3) - n(0.6))).toBe("0");
    expect(fromNumber(123456.78).exact).toBe(true);
  });

  it("handles exponent forms and negative values", () => {
    expect(fromNumber(1e-7)).toEqual({ units: BigInt(100000), exact: true });
    expect(text(n(-7500))).toBe("-7500");
    expect(text(n(1e21))).toBe("1000000000000000000000");
  });

  it("flags inputs beyond 12 decimals and rounds them half away from zero", () => {
    expect(fromNumber(1e-13)).toEqual({ units: BigInt(0), exact: false });
    expect(fromNumber(5e-13)).toEqual({ units: BigInt(1), exact: false });
    expect(fromNumber(-5e-13)).toEqual({ units: BigInt(-1), exact: false });
  });

  it("computes bills exactly as price x qty x (1 - percent) - fixed", () => {
    const b = (price: number, qty: number, percent: number, fixed: number) => {
      const r = bill(n(price), qty, n(percent), n(fixed));
      return { total: text(r.units), exact: r.exact };
    };
    expect(b(12500, 2, 0.1, 500)).toEqual({ total: "22000", exact: true }); // spec example (COMBO)
    expect(b(15000, 3, 0.1, 0)).toEqual({ total: "40500", exact: true });
    expect(b(9000, 3, 0.1, 0)).toEqual({ total: "24300", exact: true });
    expect(b(17500, 1, 0, 0)).toEqual({ total: "17500", exact: true });
    expect(b(1234.567891, 7, 0.123457, 0.5)).toEqual({ total: "7574.562900165691", exact: true }); // checked with Python Decimal
    expect(b(5000, 1, 0, 500)).toEqual({ total: "4500", exact: true });
  });

  it("round-trips through its text form", () => {
    for (const s of ["0", "-0.000000000001", "102500.75", "-7500", "500000.123456789012"]) {
      expect(toText(fromText(s))).toBe(s);
    }
  });

  it("rounds a noisy decrypted balance to whole cents", () => {
    expect(text(fromNoisyCents(100000.0041))).toBe("100000");
    expect(text(fromNoisyCents(2500.7498))).toBe("2500.75");
    expect(text(fromNoisyCents(-7500.0003))).toBe("-7500");
  });

  it("measures the error with full precision on large balances", () => {
    // the observed double itself is only accurate to ~6e-11 at this size
    expect(errorOf(499999.9900001, fromText("499999.99"))).toBeCloseTo(1e-7, 10);
    expect(errorOf(-7500, fromText("-7500"))).toBe(0);
    expect(errorOf(102500.76, fromText("102500.75"))).toBeCloseTo(0.01, 9);
  });
});
