// Package contract defines data formats shared by the client and the server
// that are packed into ciphertexts. Currently that is the encrypted
// TransactionLog: a purchase record, with every item of an order, stored as
// one CKKS vector.
//
// The functions are generic over the ciphertext type, so they work with
// ckks.ServerCrypto and ckks.ClientCrypto as well as with test doubles.
package contract
