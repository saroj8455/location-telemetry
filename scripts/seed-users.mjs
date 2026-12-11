#!/usr/bin/env node
// Seed demo users through the public API (so passwords are bcrypt-hashed exactly
// like real registrations). Idempotent: existing users are verified by logging in.
//
// Usage:  node scripts/seed-users.mjs [baseUrl]
//         baseUrl defaults to http://localhost:4200 (nginx → backend)

const BASE = (process.argv[2] ?? 'http://localhost:4200').replace(/\/$/, '');
const PASSWORD = 'Demo@1234'; // same password for every demo account

const USERS = [
  { username: 'alice', email: 'alice@demo.dev' },
  { username: 'bob', email: 'bob@demo.dev' },
  { username: 'charlie', email: 'charlie@demo.dev' },
  { username: 'diana', email: 'diana@demo.dev' },
];

async function post(path, body) {
  const res = await fetch(`${BASE}/api${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  return { status: res.status, body: await res.json().catch(() => ({})) };
}

let failed = 0;
for (const u of USERS) {
  const reg = await post('/auth/register', { ...u, password: PASSWORD });
  if (reg.status === 201) {
    console.log(`created   ${u.username.padEnd(8)} ${u.email}`);
    continue;
  }
  if (reg.status === 409) {
    const login = await post('/auth/login', { email: u.email, password: PASSWORD });
    if (login.status === 200) {
      console.log(`exists    ${u.username.padEnd(8)} ${u.email} (login OK)`);
    } else {
      failed++;
      console.log(`CONFLICT  ${u.username.padEnd(8)} ${u.email}: exists with a different password`);
    }
    continue;
  }
  failed++;
  console.log(`FAILED    ${u.username.padEnd(8)} HTTP ${reg.status} ${reg.body.error ?? ''}`);
}

console.log(`\nPassword for all demo users: ${PASSWORD}`);
process.exit(failed ? 1 : 0);
