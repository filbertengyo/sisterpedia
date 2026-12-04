// Public result types of the shop API.
import type { ProfileInfo } from "../protocol";

export type { ProfileInfo };
export interface CipherView {
  preview: string; // first 60 b64 chars + "..."
  bytes: number; // binary size
}

export interface BalanceView {
  user_id: string;
  balance: number;
  balance_raw: number;
  negative: boolean;
  enc_balance: CipherView;
}

export interface TransactResult extends BalanceView {
  transaction_id: string;
  total: number;
  total_raw: number;
  enc_total: CipherView;
  warnings: "insufficient_balance"[];
}

export interface HistoryLine {
  product_id: string;
  quantity: number;
  discount_code: string;
}

export interface HistoryItem {
  transaction_id: string;
  created_at: string;
  lines: HistoryLine[];
  total: number;
  total_raw: number;
  enc_total: CipherView;
  enc_metadata: CipherView;
  warning: "metadata_uncertain" | null;
}

export interface Catalog {
  products: { product_id: string; numeric_id: number; name: string; base_price: number; image_url?: string; zoom?: number; pan_x?: number; pan_y?: number }[];
  discounts: { code: string; numeric_id: number; percent: number; fixed: number }[];
}

export interface ShopConfig {
  profiles: string[];
  default_profile: string;
  max_value: number;
  tolerance: number;
  /** Parameters of every profile known to the crypto bridge. */
  profile_info: ProfileInfo[];
  bridge_version: string;
}

export interface ActivateResult extends BalanceView {
  status: "activated";
  profile: string;
  artifact_bytes: { public_key: number; relin_key: number; galois_keys: number };
}

/** One line of a batch purchase. */
export interface CartItem {
  productId: string;
  quantity: number;
  discountCode?: string;
}

export interface TransactBatchInput {
  userId: string;
  /** The cart, in slot order; 1..maxCartItems lines, each product at most once. */
  items: CartItem[];
}

export interface TransactInput {
  userId: string;
  productId: string;
  quantity: number;
  discountCode?: string;
}
