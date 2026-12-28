import { copyFileSync, mkdirSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

// The repository keeps exactly one logo source (docs/logo.svg). The web
// build copies it into the static directory, which is a build artifact.
const here = dirname(fileURLToPath(import.meta.url))
const repoRoot = resolve(here, '..', '..')
const publicDir = resolve(here, '..', 'public')

mkdirSync(publicDir, { recursive: true })
copyFileSync(resolve(repoRoot, 'docs', 'logo.svg'), resolve(publicDir, 'logo.svg'))
