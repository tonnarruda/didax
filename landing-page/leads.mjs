// Mostra os leads gravados na Cloudflare, do mais novo para o mais antigo.
// Rodar em landing-page/: node leads.mjs   (precisa de `npx wrangler@4 login`)
import { execFileSync } from 'node:child_process';

const kv = (...args) =>
  execFileSync('npx', ['-y', 'wrangler@4', 'kv', 'key', ...args, '--binding', 'LEADS', '--remote'], {
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'inherit'],
    env: { ...process.env, WRANGLER_HIDE_BANNER: 'true' },
  });

const keys = JSON.parse(kv('list', '--prefix', 'lead:')).map((k) => k.name).reverse();
for (const key of keys) console.log(JSON.parse(kv('get', key, '--text')));
console.log(`${keys.length} lead(s)`);
