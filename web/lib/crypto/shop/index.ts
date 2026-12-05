export { ShopError, type ShopErrorCode } from "../protocol";
export type * from "./types";

export { init, getConfig, listUsers } from "./system";
export { getCatalog } from "./catalog";
export { activate, getBalance, topup } from "./accounts";
export { transact, transactBatch, getHistory } from "./transactions";
export { exportKeys, importKeys, deleteLocalKeys } from "./keys";
export { getCart, saveCart } from "./cart";
export { onExchange, type Exchange } from "./server";
export { onRpc, type RpcCall } from "./rpc";
export { onOperation, type Operation } from "./operations";
export * as audit from "./audit";
export type { AuditCheck, AuditReport, Ledger, LedgerLine, LedgerTransaction } from "./audit";
