// Bootstraps Jellyfin + Seerr for acceptance tests, then injects the CI API key.
import { spawn } from 'node:child_process';
import { readFileSync, writeFileSync } from 'node:fs';

const JELLYFIN = 'http://jellyfin:8096';
const SEERR = 'http://localhost:5055/api/v1';
const SETTINGS = '/app/config/settings.json';
const USER = { username: 'admin', password: 'password', email: 'admin@example.com' };

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function waitFor(url, attempts = 90) {
    for (let i = 0; i < attempts; i++) {
        try {
            if ((await fetch(url)).ok) return;
        } catch { }
        await sleep(1000);
    }
    throw new Error(`timeout waiting for ${url}`);
}

// Retries network errors and 5xx: Jellyfin reports healthy before its wizard API is ready on slow runners.
async function call(method, url, body, headers = {}, attempts = 30) {
    for (let i = 1; ; i++) {
        let res;
        let error;
        try {
            res = await fetch(url, {
                method,
                headers: { 'Content-Type': 'application/json', ...headers },
                body: body ? JSON.stringify(body) : undefined,
            });
        } catch (e) {
            error = e;
        }
        if (res?.ok) return res;
        if (res) {
            error = new Error(`${method} ${url}: ${res.status} ${await res.text()}`);
            if (res.status < 500) throw error;
        }
        if (i >= attempts) throw error;
        console.log(`retrying (${i}/${attempts}): ${error.message}`);
        await sleep(2000);
    }
}

async function setupJellyfin() {
    await waitFor(`${JELLYFIN}/System/Info/Public`);
    const info = await (await fetch(`${JELLYFIN}/System/Info/Public`)).json();
    if (info.StartupWizardCompleted) return;
    await call('POST', `${JELLYFIN}/Startup/Configuration`, {
        UICulture: 'en-US',
        MetadataCountryCode: 'US',
        PreferredMetadataLanguage: 'en',
    });
    // GET initialises the default user that the POST then renames.
    await call('GET', `${JELLYFIN}/Startup/User`);
    await call('POST', `${JELLYFIN}/Startup/User`, { Name: USER.username, Password: USER.password });
    await call('POST', `${JELLYFIN}/Startup/RemoteAccess`, {
        EnableRemoteAccess: true,
        EnableAutomaticPortMapping: false,
    });
    await call('POST', `${JELLYFIN}/Startup/Complete`);
    console.log('Jellyfin wizard completed');
}

async function setupSeerr() {
    await waitFor(`${SEERR}/status`);
    await call('POST', `${SEERR}/auth/jellyfin`, {
        ...USER,
        hostname: 'jellyfin',
        port: 8096,
        useSsl: false,
        urlBase: '',
        serverType: 2,
    });
    console.log('Seerr admin user created');
}

const seerr = spawn('node', ['/app/dist/index.js'], {
    cwd: '/app',
    env: { ...process.env, NODE_ENV: 'production' },
    stdio: 'inherit',
});

try {
    await setupJellyfin();
    await setupSeerr();
} finally {
    if (seerr.exitCode === null) {
        const exited = new Promise((r) => seerr.once('exit', r));
        seerr.kill('SIGTERM');
        await exited;
    }
}

const seed = JSON.parse(readFileSync('/seed/settings.json', 'utf8'));
const settings = JSON.parse(readFileSync(SETTINGS, 'utf8'));
settings.main.apiKey = seed.main.apiKey;
settings.public.initialized = true;
writeFileSync(SETTINGS, JSON.stringify(settings, null, 1));
console.log('API key injected, init complete');
