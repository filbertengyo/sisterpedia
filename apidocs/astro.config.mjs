// @ts-check
import starlight from '@astrojs/starlight'
import { defineConfig } from 'astro/config'
import starlightOpenAPI, { openAPISidebarGroups } from 'starlight-openapi'

// the deploy workflow sets these.
const site = process.env.DOCS_SITE || 'http://localhost:4321'
const base = process.env.DOCS_BASE || '/'

export default defineConfig({
  site,
  base,
  trailingSlash: 'always',
  integrations: [
    starlight({
      title: 'Sisterpedia Docs',
      description: 'REST API and Go package reference for Sisterpedia, an encrypted shop built on CKKS.',
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/filbertengyo/sisterpedia' }],
      customCss: ['./src/styles/openapi.css'],
      editLink: { baseUrl: 'https://github.com/filbertengyo/sisterpedia/edit/main/apidocs/' },
      plugins: [
        starlightOpenAPI([
          {
            base: 'api',
            schema: '../docs/openapi.yaml',
            sidebar: { label: 'REST API', collapsed: false, operations: { badges: true } },
          },
        ]),
      ],
      sidebar: [
        {
          label: 'Guides',
          items: [
            { label: 'Overview', link: '/' },
            { label: 'Quickstart', link: '/guides/quickstart/' },
            { label: 'CKKS profiles and limits', link: '/guides/profiles/' },
          ],
        },
        ...openAPISidebarGroups,
        {
          label: 'Go packages',
          items: [
            { label: 'Overview', link: '/go-packages/' },
            { label: 'ckks', link: '/go/pkg/ckks/' },
            { label: 'codec', link: '/go/pkg/codec/' },
            { label: 'contract', link: '/go/pkg/contract/' },
            { label: 'monoclock', link: '/go/pkg/monoclock/' },
            { label: 'util', link: '/go/pkg/util/' },
          ],
        },
      ],
    }),
  ],
})
