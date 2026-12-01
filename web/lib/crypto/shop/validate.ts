import { ShopError } from "../protocol";
import { MAX_VALUE } from "./config";

export function assertAmount(name: string, value: unknown): asserts value is number {
  if (typeof value !== "number" || !Number.isFinite(value)) {
    throw new ShopError("invalid_input", `${name} must be a number`);
  }
  if (Math.abs(value) > MAX_VALUE) {
    throw new ShopError("value_out_of_range", `${name} must not exceed ${MAX_VALUE}`);
  }
}
