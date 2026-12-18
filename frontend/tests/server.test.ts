import { describe, expect, it } from 'vitest';
import { developmentServer } from '../config/server.ts';

const env = {
  APP_HOST: '127.0.0.1',
  APP_PORT: '8080',
  WEB_PORT: '5173'
};

describe('development server', () => {
  it.each([
    ['127.0.0.1', 'http://127.0.0.1:8080'],
    ['::1', 'http://[::1]:8080']
  ])('routes API requests to %s', (host, target) => {
    expect(developmentServer({ ...env, APP_HOST: host })).toEqual({
      port: 5173,
      strictPort: true,
      proxy: { '^/api/': target }
    });
  });

  it('accepts both port boundaries', () => {
    const server = developmentServer({ ...env, APP_PORT: '1', WEB_PORT: '65535' });
    expect(server.port).toBe(65535);
    expect(server.proxy).toEqual({ '^/api/': 'http://127.0.0.1:1' });
  });

  it('rejects a missing port', () => {
    expect(() => developmentServer({ APP_HOST: env.APP_HOST, APP_PORT: env.APP_PORT })).toThrow('WEB_PORT');
  });

  it.each([
    ['APP_HOST', ''],
    ['APP_HOST', 'localhost'],
    ['APP_PORT', '1e3'],
    ['WEB_PORT', '0x50'],
    ['APP_PORT', '0'],
    ['WEB_PORT', '65536'],
    ['WEB_PORT', '5173.5'],
    ['WEB_PORT', '8080']
  ])('rejects invalid %s (%s)', (key, value) => {
    expect(() => developmentServer({ ...env, [key]: value })).toThrow(key);
  });
});
