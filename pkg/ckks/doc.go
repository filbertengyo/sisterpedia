// Package ckks wraps the CKKS scheme of Lattigo (see LibraryVersion) with the
// types the shop protocol needs: profiles, keys, ciphertexts and arithmetic on
// encrypted values.
//
// The roles are split by what each side may hold:
//
//   - The client owns a Keyset (secret, public, relinearization and rotation
//     keys) and uses a ClientCrypto to encrypt and decrypt.
//   - The server only ever sees the PublicKeyset. With a ServerCrypto it can
//     encrypt and, through an Evaluator, add and multiply ciphertexts, but it
//     cannot decrypt.
//
// Every key and ciphertext carries the Profile it was made with, and mixing
// profiles is an error. Results of decryption are approximate (CKKS is an
// approximate scheme); round them when an integer is expected.
//
// All errors wrap one of the Err* sentinels below; test them with errors.Is.
package ckks
