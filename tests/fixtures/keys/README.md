# TEST ONLY key fixtures

**These keys are public test fixtures. Never use them for a real account.**
Anything encrypted under them can be decrypted by anyone with this repository.

| File | Profile | Contents |
|---|---|---|
| `test-only-p1.zip` | `p1` | Key bundle in the export format, version 2 (`metadata.json`, `secret.key`, `public.key`, `relin.key`, `galois-0.key` … `galois-3.key`), about 8.7 MB |
| `test-only-p2.zip` | `p2` | Same, for the `p2` profile (about 28 MB) |
| `test-only-p1-invalid-mismatched.zip` | `p1` | **Invalid on purpose.** Every file is well formed, but `public.key` belongs to a different keyset. Importing it must fail with `keys_mismatch`. |

Each bundle is the same format the browser writes for `exportKeys` and accepts
in `importKeys` (see `web/lib/crypto/worker/bundle.ts`). Each `metadata.json`
carries `"user_id": "test-only"` and a TEST ONLY note.

`web/lib/crypto/worker/fixture.test.ts` imports all of them on every CI run: the
valid bundles must stay loadable and the invalid one must stay rejected as the
format and the bridge change.

## Regenerating

```sh
make wasm
cd web
npm run fixtures:keys -- p1                 # or p2
npm run fixtures:keys -- p1 --mismatched    # invalid bundle
```

Regenerating creates new keys: anything encrypted under the old fixture
(for example recorded test data) has to be regenerated too.
