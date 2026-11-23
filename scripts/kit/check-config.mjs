// The config check: refuses an openspec/config.yaml that OpenSpec would
// misread. Part of the check command (scripts/check.sh).
//
// Usage: node scripts/kit/check-config.mjs
//
// It refuses:
//   - a config that does not parse as YAML, or whose top level is not a mapping;
//   - a schema that the pinned OpenSpec does not know;
//   - a `rules` value that is not a mapping of artifact ids to lists;
//   - a key under `rules` that names no artifact of the configured schema;
//   - a rule that is not plain text: not a string, or an empty string;
//   - a `context` that is not a string, is empty, or is over 50 KB in UTF-8;
//   - an `operations` key other than apply and archive, an operation with a key
//     other than guidance, and a guidance line that is not plain text.
//
// OpenSpec 2.1.1 does not refuse these. It drops the whole context, or the
// whole guidance list of an operation, and prints only a warning.
//
// Why Node and not sh: the check needs a real YAML parser, and sh has none.
// It uses the `yaml` package from the pinned OpenSpec install in
// tools/openspec/, the same parser OpenSpec reads the config with. OpenSpec
// already needs Node 22.20 or newer, so this adds no tool.
//
// The schema's artifact list comes from the pinned OpenSpec itself
// (`openspec schemas --json`), so a project-local schema is checked too.
// OpenSpec only warns about an unknown rules key, and only when it matches no
// artifact of any schema. This check is stricter: the key must name an
// artifact of the configured schema. No `openspec validate` step stands in
// for this check.

import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..');
const configRel = 'openspec/config.yaml';
const configPath = path.join(root, configRel);
const toolDir = path.join(root, 'tools', 'openspec');
const openspecBin = path.join(toolDir, 'node_modules', '.bin', 'openspec');

const problems = [];

function kindOf(value) {
  if (value === null) return 'empty (null)';
  if (Array.isArray(value)) return 'a list';
  if (typeof value === 'object') return 'a mapping';
  return `a ${typeof value}`;
}

function fail(message) {
  console.error(`check-config: ${message}`);
  process.exit(1);
}

if (!existsSync(path.join(toolDir, 'node_modules'))) {
  fail('the pinned OpenSpec is not installed. Run: npm ci --prefix tools/openspec');
}
if (!existsSync(configPath)) {
  fail(`${configRel} does not exist.`);
}

// The parser is loaded from tools/openspec/, not from this script's folder.
const { parseDocument } = createRequire(path.join(toolDir, 'package.json'))('yaml');

const doc = parseDocument(readFileSync(configPath, 'utf8'));
if (doc.errors.length > 0) {
  for (const error of doc.errors) {
    console.error(`check-config: ${configRel} does not parse: ${error.message}`);
  }
  process.exit(1);
}
const config = doc.toJS();
if (config === null || typeof config !== 'object' || Array.isArray(config)) {
  fail(`${configRel} is not a YAML mapping at its top level.`);
}

if (typeof config.schema !== 'string' || config.schema.length === 0) {
  fail(`${configRel} has no schema. Set the key schema to a schema name, such as spec-driven.`);
}

let schemas;
try {
  const out = execFileSync(openspecBin, ['schemas', '--json'], {
    cwd: root,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
    env: { ...process.env, CI: '1', OPENSPEC_NO_UPDATE_CHECK: '1' },
  });
  schemas = JSON.parse(out);
} catch (error) {
  fail(`could not list the schemas with the pinned OpenSpec: ${String(error.message).split('\n')[0]}`);
}
const schema = Array.isArray(schemas) ? schemas.find((s) => s && s.name === config.schema) : undefined;
if (!schema || !Array.isArray(schema.artifacts)) {
  const known = Array.isArray(schemas) ? schemas.map((s) => s.name).join(', ') : 'none';
  fail(
    `the schema '${config.schema}' is not a valid schema of the pinned OpenSpec. ` +
      `Known schemas: ${known}. OpenSpec leaves an invalid project schema out of this list; ` +
      `run: openspec schema validate ${config.schema}`,
  );
}
const artifacts = new Set(schema.artifacts);

if (config.rules !== undefined) {
  const rules = config.rules;
  if (rules === null || typeof rules !== 'object' || Array.isArray(rules)) {
    problems.push('rules must be a mapping from artifact ids to lists of rules.');
  } else {
    for (const [artifact, list] of Object.entries(rules)) {
      if (!artifacts.has(artifact)) {
        problems.push(
          `rules.${artifact} names no artifact of the schema '${config.schema}'. ` +
            `Its artifacts are: ${[...artifacts].join(', ')}.`,
        );
      }
      if (!Array.isArray(list)) {
        problems.push(`rules.${artifact} must be a list of rules, one string per item.`);
        continue;
      }
      list.forEach((rule, i) => {
        if (typeof rule !== 'string') {
          problems.push(`rules.${artifact}[${i}] is ${kindOf(rule)}, not plain text. Write the rule as one string.`);
        } else if (rule.trim().length === 0) {
          problems.push(`rules.${artifact}[${i}] is an empty string. OpenSpec drops it; remove it.`);
        }
      });
    }
  }
}

// OpenSpec's MAX_CONTEXT_SIZE (dist/core/project-config.js).
const maxContextBytes = 50 * 1024;
if (config.context !== undefined) {
  const context = config.context;
  if (typeof context !== 'string') {
    problems.push('context must be one string (a YAML block such as `context: |`), not a mapping or a list.');
  } else if (context.trim().length === 0) {
    problems.push('context is empty. OpenSpec drops it; remove the key or write the context.');
  } else {
    const bytes = Buffer.byteLength(context, 'utf8');
    if (bytes > maxContextBytes) {
      problems.push(`context is ${bytes} bytes, over OpenSpec's limit of ${maxContextBytes}. OpenSpec drops it; shorten it.`);
    }
  }
}

// The operation ids that OpenSpec 2.1.1 reads. It drops any other key.
const operationIds = new Set(['apply', 'archive']);
if (config.operations !== undefined) {
  const operations = config.operations;
  if (operations === null || typeof operations !== 'object' || Array.isArray(operations)) {
    problems.push('operations must be a mapping from operation ids (apply, archive) to settings.');
  } else {
    for (const [id, operation] of Object.entries(operations)) {
      if (!operationIds.has(id)) {
        problems.push(`operations.${id} is not an operation OpenSpec reads. Use only: ${[...operationIds].join(', ')}.`);
        continue;
      }
      if (operation === null || typeof operation !== 'object' || Array.isArray(operation)) {
        problems.push(`operations.${id} must be a mapping with the one key guidance.`);
        continue;
      }
      for (const key of Object.keys(operation)) {
        if (key !== 'guidance') {
          problems.push(`operations.${id}.${key} is not a key OpenSpec reads. Use only guidance.`);
        }
      }
      if (operation.guidance === undefined) continue;
      if (!Array.isArray(operation.guidance)) {
        problems.push(`operations.${id}.guidance must be a list of lines, one string per item.`);
        continue;
      }
      operation.guidance.forEach((line, i) => {
        if (typeof line !== 'string') {
          problems.push(
            `operations.${id}.guidance[${i}] is ${kindOf(line)}, not plain text. Write the line as one string. ` +
              `OpenSpec drops the whole guidance list of ${id} for it.`,
          );
        } else if (line.trim().length === 0) {
          problems.push(`operations.${id}.guidance[${i}] is an empty string. Remove it.`);
        }
      });
    }
  }
}

if (problems.length > 0) {
  for (const p of problems) console.error(`check-config: ${configRel}: ${p}`);
  process.exit(1);
}

const ruleCount = config.rules ? Object.keys(config.rules).length : 0;
const opCount = config.operations ? Object.keys(config.operations).length : 0;
console.log(
  `OpenSpec config ok: schema ${config.schema}, rules for ${ruleCount} artifact(s), guidance for ${opCount} operation(s).`,
);
