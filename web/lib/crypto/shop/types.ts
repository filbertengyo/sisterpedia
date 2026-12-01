// Public result types of the shop API.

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

export interface HistoryItem {
  transaction_id: string;
  created_at: string;
  product_id: string;
  quantity: number;
  discount_code: string;
  total: number;
  total_raw: number;
  enc_total: CipherView;
  enc_metadata: CipherView;
  warning: "metadata_uncertain" | null;
}

export interface Catalog {
  products: { product_id: string; numeric_id: number; name: string; base_price: number }[];
  discounts: { code: string; numeric_id: number; percent: number; fixed: number }[];
}

export interface ShopConfig {
  profiles: string[];
  default_profile: string;
  max_value: number;
  tolerance: number;
}

export interface ActivateResult {
  status: "activated";
  enc_balance: CipherView;
  artifact_bytes: { public_key: number; relin_key: number };
}

export interface TransactInput {
  userId: string;
  productId: string;
  quantity: number;
  discountCode?: string;
}
