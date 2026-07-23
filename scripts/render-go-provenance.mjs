#!/usr/bin/env node

import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const repoDir = join(dirname(fileURLToPath(import.meta.url)), '..');
const provenancePath = join(repoDir, 'PROVENANCE.md');
const begin = '<!-- BEGIN GENERATED GO PROVENANCE -->';
const end = '<!-- END GENERATED GO PROVENANCE -->';
const current = readFileSync(provenancePath, 'utf8');
const beginIndex = current.indexOf(begin);
const endIndex = current.indexOf(end);
if (beginIndex < 0 || endIndex <= beginIndex) {
  throw new Error('PROVENANCE.md lacks generated Go provenance markers');
}

const files = execFileSync('git', ['ls-files', '--', '*.go'], {
  cwd: repoDir,
  encoding: 'utf8',
}).trim().split('\n').filter(Boolean).filter((file) => existsSync(join(repoDir, file))).sort();

const rows = [
  '| Go file | Current provenance status |',
  '| --- | --- |',
];
for (const file of files) {
  const source = readFileSync(join(repoDir, file), 'utf8');
  const generated = source.slice(0, 300).includes('Code generated');
  const status = generated
    ? 'Generated from committed ApiMind contract source; covered by the BUSL-1.1 Server implementation license.'
    : 'Independently implemented ApiMind Go source; covered by BUSL-1.1.';
  rows.push(`| \`${file}\` | ${status} |`);
}

const replacement = `${begin}\n${rows.join('\n')}\n${end}`;
const updated = current.slice(0, beginIndex) + replacement + current.slice(endIndex + end.length);
writeFileSync(provenancePath, updated.endsWith('\n') ? updated : `${updated}\n`);
