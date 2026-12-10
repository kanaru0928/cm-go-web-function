import { spawn } from 'node:child_process';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const binaryPath = resolve(dirname(fileURLToPath(import.meta.url)), './main');

const child = spawn(binaryPath, { stdio: 'inherit' });
child.on('exit', (code) => {
  process.exit(code ?? 1);
});
for (const sig of ['SIGINT', 'SIGTERM']) {
  process.on(sig, () => child.kill(sig));
}
