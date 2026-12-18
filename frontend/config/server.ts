import { isIP } from 'node:net';
import type { ServerOptions } from 'vite';

function isPort(value: number): boolean {
  return Number.isInteger(value) && value >= 1 && value <= 65535;
}

function parsePort(name: string, value = ''): number {
  const port = Number(value);
  if (!/^\d+$/.test(value) || !isPort(port)) {
    throw new Error(`${name} must be between 1 and 65535`);
  }
  return port;
}

export function developmentServer(env: Record<string, string>): ServerOptions {
  const host = env.APP_HOST ?? '';
  const ipVersion = isIP(host);
  if (ipVersion === 0) {
    throw new Error('APP_HOST must be an IP address');
  }

  const apiPort = parsePort('APP_PORT', env.APP_PORT);
  const webPort = parsePort('WEB_PORT', env.WEB_PORT);
  if (apiPort === webPort) {
    throw new Error('WEB_PORT and APP_PORT must be different');
  }

  const address = ipVersion === 6 ? `[${host}]` : host;
  return {
    port: webPort,
    strictPort: true,
    proxy: {
      '^/api/': `http://${address}:${apiPort}`
    }
  };
}
