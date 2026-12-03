// Exact money arithmetic for the audit reference: integers in units of
// 1e-12 Rp (BigInt), so neither CKKS noise nor binary floating point ever
// enters the reference. Inputs with up to 6 decimals (amounts, prices,
// discount fractions) multiply without any rounding.

export const DECIMALS = 12;
// BigInt(...) instead of literals: the project targets ES2017.
const ZERO = BigInt(0);
const ONE = BigInt(1);
const TWO = BigInt(2);
const TEN = BigInt(10);
const SCALE = TEN ** BigInt(DECIMALS);

export interface Exact {
  units: bigint;
  /** False when the input had more than 12 decimals and had to be rounded. */
  exact: boolean;
}

function pow10(n: number): bigint {
  return TEN ** BigInt(n);
}

/** Rounds num/den half away from zero. */
function divRound(num: bigint, den: bigint): bigint {
  const q = num / den;
  const r = num % den;
  if (TWO * (r < ZERO ? -r : r) >= den) return q + (num < ZERO ? -ONE : ONE);
  return q;
}

/**
 * The exact value of the shortest decimal form of a JS number (what the user
 * typed: 2500.75 is 2500.75, not its binary approximation 2500.7500000000000…).
 */
export function fromNumber(x: number): Exact {
  if (!Number.isFinite(x)) throw new RangeError(`not a finite number: ${x}`);
  const [mantissa, exponent = "0"] = String(x).split("e");
  const negative = mantissa.startsWith("-");
  const [int, frac = ""] = mantissa.replace("-", "").split(".");
  const digits = BigInt(int + frac);
  const decimals = frac.length - Number(exponent);

  let units: bigint;
  let exact = true;
  if (decimals <= DECIMALS) {
    units = digits * pow10(DECIMALS - decimals);
  } else {
    units = divRound(digits, pow10(decimals - DECIMALS));
    exact = false;
  }
  return { units: negative ? -units : units, exact };
}

/** A decrypted (noisy) amount rounded to whole cents. */
export function fromNoisyCents(x: number): bigint {
  return BigInt(Math.round(x * 100)) * pow10(DECIMALS - 2);
}

/**
 * Bill of a transaction, as the server computes it: price x qty x (1 - percent) - fixed.
 * Exact: price and percent have at most 6 decimals each, so price x (1 - percent)
 * is a whole number of units again after dividing by the scale.
 */
export function bill(price: bigint, quantity: number, percent: bigint, fixed: bigint): Exact {
  const product = price * BigInt(quantity) * (SCALE - percent);
  const exact = product % SCALE === ZERO;
  return { units: (exact ? product / SCALE : divRound(product, SCALE)) - fixed, exact };
}

/** Exact decimal text, e.g. "102500.75" or "-7500". */
export function toText(units: bigint): string {
  const negative = units < ZERO;
  const abs = negative ? -units : units;
  const int = abs / SCALE;
  const frac = (abs % SCALE).toString().padStart(DECIMALS, "0").replace(/0+$/, "");
  return `${negative ? "-" : ""}${int}${frac ? `.${frac}` : ""}`;
}

export function fromText(text: string): bigint {
  const negative = text.startsWith("-");
  const [int, frac = ""] = text.replace("-", "").split(".");
  const units = BigInt(int) * SCALE + BigInt(frac.padEnd(DECIMALS, "0") || "0");
  return negative ? -units : units;
}

/** Signed distance from an exact value to an observed (decrypted) number. */
export function errorOf(observed: number, reference: bigint): number {
  // Split so that large balances keep full precision in the fractional part.
  const int = reference / SCALE;
  const frac = Number(reference % SCALE) / Number(SCALE);
  return observed - Number(int) - frac;
}
