#!/usr/bin/env node
/**
 * Safely loads .env.test without shell parsing (so semicolons and '$' in
 * Reddit cookies are preserved literally even if unquoted), then runs the
 * given command with the loaded environment variables.
 *
 * Usage: node scripts/run-with-env.js <cmd> [args...]
 */

import fs from "fs";
import path from "path";
import { spawn } from "child_process";

const envPath = path.resolve(process.cwd(), ".env.test");
const env = { ...process.env };

if (fs.existsSync(envPath)) {
  const content = fs.readFileSync(envPath, "utf8");
  for (const rawLine of content.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line || line.startsWith("#")) continue;
    const eqIndex = line.indexOf("=");
    if (eqIndex === -1) continue;

    let key = line.slice(0, eqIndex).trim();
    if (key.startsWith("export ")) {
      key = key.slice(7).trim();
    }
    let val = line.slice(eqIndex + 1).trim();

    if (
      (val.startsWith('"') && val.endsWith('"') && val.length >= 2) ||
      (val.startsWith("'") && val.endsWith("'") && val.length >= 2)
    ) {
      val = val.slice(1, -1);
    }

    if (key && !(key in process.env)) {
      env[key] = val;
    }
  }
}

const [cmd, ...args] = process.argv.slice(2);
if (!cmd) {
  console.error("Usage: node scripts/run-with-env.js <cmd> [args...]");
  process.exit(1);
}

const child = spawn(cmd, args, { env, stdio: "inherit", shell: false });
child.on("exit", (code, signal) => {
  if (signal) {
    process.kill(process.pid, signal);
  } else {
    process.exit(code ?? 1);
  }
});
