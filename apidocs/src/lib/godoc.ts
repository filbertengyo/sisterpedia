// Turns doc2go's embed-mode fragments (src/generated/go/pkg/<name>/index.html)
// into parts a Starlight page can render.

import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

export type Part = { kind: 'html'; html: string } | { kind: 'code'; code: string; lang: string }

export interface Heading {
  depth: number
  slug: string
  text: string
}

export interface GoPackage {
  name: string
  description: string
  parts: Part[]
  headings: Heading[]
}

const root = join(process.cwd(), 'src', 'generated', 'go', 'pkg')

function decode(html: string): string {
  return html
    .replace(/<[^>]+>/g, '')
    .replace(/&#(\d+);/g, (_, n) => String.fromCodePoint(Number(n)))
    .replace(/&#x([0-9a-f]+);/gi, (_, n) => String.fromCodePoint(parseInt(n, 16)))
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&amp;/g, '&')
}

function transform(name: string, html: string): GoPackage {
  // The page title replaces doc2go's "package <name>" heading.
  html = html.replace(/<h2 id="pkg-overview">[\s\S]*?<\/h2>/, '')

  // The first paragraph of the package doc, as the page description.
  const firstParagraph = decode(html.match(/<p>([\s\S]*?)(?=<p>|<details|<h\d|$)/)?.[1] ?? '')
  const description = (firstParagraph.replace(/\s+/g, ' ').match(/^.*?\.(\s|$)/)?.[0] ?? firstParagraph).trim()

  // Starlight's "On this page" replaces doc2go's own index.
  html = html.replace(/<h3 id="pkg-index">[\s\S]*?(?=<h3 )/, '')

  // doc2go starts at h3 (sections), h4 (types, funcs), h5 (methods).
  // Shift up one level so sections are h2 like on every other page.
  html = html.replace(/<(\/?)h([3-5])\b/g, (_, slash, level) => `<${slash}h${Number(level) - 1}`)

  const headings: Heading[] = []
  for (const m of html.matchAll(/<h([2-4]) id="([^"]+)">([\s\S]*?)<\/h\1>/g)) {
    headings.push({ depth: Number(m[1]), slug: m[2], text: decode(m[3]).trim() })
  }

  // Split out <pre> blocks. Styled ones are highlighted Go (declarations,
  // examples); unstyled ones are example output or preformatted doc text.
  const parts: Part[] = []
  let last = 0
  for (const m of html.matchAll(/<pre( style="[^"]*")?>([\s\S]*?)<\/pre>/g)) {
    parts.push({ kind: 'html', html: html.slice(last, m.index) })
    parts.push({ kind: 'code', code: decode(m[2]).replace(/\n$/, ''), lang: m[1] ? 'go' : 'text' })
    last = m.index! + m[0].length
  }
  parts.push({ kind: 'html', html: html.slice(last) })

  return { name, description, parts, headings }
}

export function loadGoPackages(): GoPackage[] {
  if (!existsSync(root)) {
    throw new Error(`${root} is missing: run "npm run prepare-content" (part of dev/build) first`)
  }
  return readdirSync(root, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => transform(entry.name, readFileSync(join(root, entry.name, 'index.html'), 'utf8')))
}
