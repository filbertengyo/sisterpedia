// Generates the Go package reference for ./pkg/... with doc2go in embed mode.
// src/pages/go/pkg/[pkg].astro renders them inside the Starlight layout.

import { execFileSync } from 'node:child_process'
import { rmSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const apidocs = join(dirname(fileURLToPath(import.meta.url)), '..')
const repo = join(apidocs, '..')

const DOC2GO = 'go.abhg.dev/doc2go@v0.12.2'

const out = join(apidocs, 'src', 'generated', 'go')
rmSync(out, { recursive: true, force: true })
execFileSync(
  'go',
  [
    'run', DOC2GO,
    '-embed',
    '-out', out,
    '-home', 'github.com/filbertengyo/sisterpedia',
    '-rel-link-style', 'directory', // links like ../util/ match the site's routes
    '-pagefind=false',
    './pkg/...',
  ],
  { cwd: repo, stdio: 'inherit' },
)
console.log(`doc2go: wrote ${out}`)
