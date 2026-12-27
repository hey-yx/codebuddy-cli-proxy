import fs from 'node:fs';
import http from 'node:http';
import https from 'node:https';
import net from 'node:net';
import tls from 'node:tls';
import zlib from 'node:zlib';

const sockPath = process.argv[2];
if (!sockPath) {
  process.stderr.write('missing socket path\n');
  process.exit(2);
}

const MAX_AGENTS = 256;
const agentCache = new Map();

function normalizeProxy(raw) {
  const s = String(raw || '').trim();
  if (!s) return null;
  let u = s;
  if (!u.includes('://')) {
    const parts = u.split(':');
    if (parts.length === 4 && /^\d+$/.test(parts[1])) {
      u = `http://${encodeURIComponent(parts[2])}:${encodeURIComponent(parts[3])}@${parts[0]}:${parts[1]}`;
    } else {
      u = `http://${u}`;
    }
  }
  const parsed = new URL(u);
  const scheme = parsed.protocol.replace(/:$/, '').toLowerCase();
  if (!['http', 'https', 'socks5', 'socks5h'].includes(scheme)) {
    throw new Error(`unsupported proxy scheme: ${scheme}`);
  }
  const port = parsed.port ? Number(parsed.port) : scheme === 'https' ? 443 : scheme === 'http' ? 80 : 0;
  if (!port) throw new Error('proxy requires port');
  return {
    scheme,
    host: parsed.hostname,
    port,
    username: decodeURIComponent(parsed.username || ''),
    password: decodeURIComponent(parsed.password || ''),
  };
}

function connectSocket(host, port, timeoutMs, useTls, servername) {
  return new Promise((resolve, reject) => {
    let settled = false;
    const onErr = (err) => {
      if (settled) return;
      settled = true;
      reject(err);
    };
    const sock = useTls
      ? tls.connect({ host, port, servername: servername || host, ALPNProtocols: ['http/1.1'] })
      : net.connect({ host, port });
    const timer = setTimeout(() => {
      sock.destroy(new Error(`proxy connect timeout (${timeoutMs}ms)`));
    }, timeoutMs);
    sock.once('error', (err) => {
      clearTimeout(timer);
      onErr(err);
    });
    sock.once(useTls ? 'secureConnect' : 'connect', () => {
      clearTimeout(timer);
      if (settled) {
        sock.destroy();
        return;
      }
      settled = true;
      sock.removeListener('error', onErr);
      resolve(sock);
    });
  });
}

function readExact(sock, n, timeoutMs) {
  return new Promise((resolve, reject) => {
    let buf = Buffer.alloc(0);
    const onData = (chunk) => {
      buf = Buffer.concat([buf, chunk]);
      if (buf.length >= n) {
        cleanup();
        if (buf.length > n) sock.unshift(buf.subarray(n));
        resolve(buf.subarray(0, n));
      }
    };
    const onErr = (err) => { cleanup(); reject(err); };
    const onEnd = () => { cleanup(); reject(new Error('unexpected EOF from proxy')); };
    const timer = setTimeout(() => { cleanup(); reject(new Error('proxy handshake timeout')); }, timeoutMs);
    const cleanup = () => {
      clearTimeout(timer);
      sock.removeListener('data', onData);
      sock.removeListener('error', onErr);
      sock.removeListener('end', onEnd);
    };
    sock.on('data', onData);
    sock.once('error', onErr);
    sock.once('end', onEnd);
  });
}

async function openHttpProxyTunnel(proxy, targetHost, targetPort, isTargetTls, timeoutMs) {
  const sock = await connectSocket(proxy.host, proxy.port, timeoutMs, proxy.scheme === 'https', proxy.host);
  try {
    const authority = targetHost.includes(':') ? `[${targetHost}]:${targetPort}` : `${targetHost}:${targetPort}`;
    const lines = [`CONNECT ${authority} HTTP/1.1`, `Host: ${authority}`];
    if (proxy.username || proxy.password) {
      const token = Buffer.from(`${proxy.username}:${proxy.password}`).toString('base64');
      lines.push(`Proxy-Authorization: Basic ${token}`);
    }
    lines.push('', '');
    sock.write(lines.join('\r\n'));

    const headerBuf = await new Promise((resolve, reject) => {
      let acc = Buffer.alloc(0);
      const timer = setTimeout(() => { cleanup(); reject(new Error('CONNECT response timeout')); }, timeoutMs);
      const onData = (chunk) => {
        acc = Buffer.concat([acc, chunk]);
        const idx = acc.indexOf('\r\n\r\n');
        if (idx !== -1) {
          cleanup();
          const rest = acc.subarray(idx + 4);
          if (rest.length > 0) sock.unshift(rest);
          resolve(acc.subarray(0, idx).toString('latin1'));
        } else if (acc.length > 16384) {
          cleanup();
          reject(new Error('CONNECT response too large'));
        }
      };
      const onErr = (err) => { cleanup(); reject(err); };
      const onEnd = () => { cleanup(); reject(new Error('proxy closed during CONNECT')); };
      const cleanup = () => {
        clearTimeout(timer);
        sock.removeListener('data', onData);
        sock.removeListener('error', onErr);
        sock.removeListener('end', onEnd);
      };
      sock.on('data', onData);
      sock.once('error', onErr);
      sock.once('end', onEnd);
    });

    const firstLine = headerBuf.split('\r\n')[0] || '';
    const m = /^HTTP\/1\.[01]\s+(\d{3})/.exec(firstLine);
    if (!m || m[1] !== '200') {
      throw new Error(`HTTP proxy CONNECT failed: ${firstLine}`);
    }
    if (!isTargetTls) return sock;
    return await wrapTls(sock, targetHost, timeoutMs);
  } catch (err) {
    sock.destroy();
    throw err;
  }
}

async function openSocks5Tunnel(proxy, targetHost, targetPort, isTargetTls, timeoutMs) {
  const sock = await connectSocket(proxy.host, proxy.port, timeoutMs, false, proxy.host);
  try {
    const hasAuth = Boolean(proxy.username || proxy.password);
    sock.write(hasAuth ? Buffer.from([0x05, 0x02, 0x00, 0x02]) : Buffer.from([0x05, 0x01, 0x00]));
    const greet = await readExact(sock, 2, timeoutMs);
    if (greet[0] !== 0x05) throw new Error('socks5: invalid greeting');
    if (greet[1] === 0x02) {
      const u = Buffer.from(proxy.username || '', 'utf8');
      const p = Buffer.from(proxy.password || '', 'utf8');
      if (!hasAuth || u.length > 255 || p.length > 255) {
        throw new Error('socks5: invalid credentials');
      }
      sock.write(Buffer.concat([Buffer.from([0x01, u.length]), u, Buffer.from([p.length]), p]));
      const auth = await readExact(sock, 2, timeoutMs);
      if (auth[1] !== 0x00) throw new Error('socks5: authentication failed');
    } else if (greet[1] !== 0x00) {
      throw new Error(`socks5: unsupported auth method 0x${greet[1].toString(16)}`);
    }

    const ipv = net.isIP(targetHost);
    let addrBuf;
    if (ipv === 4) {
      addrBuf = Buffer.concat([Buffer.from([0x01]), Buffer.from(targetHost.split('.').map(Number))]);
    } else if (ipv === 6) {
      // Expand IPv6 address into 16 bytes
      const parts = targetHost.split('::');
      const left = parts[0] ? parts[0].split(':') : [];
      const right = parts.length === 2 && parts[1] ? parts[1].split(':') : [];
      const full = [...left, ...new Array(Math.max(0, 8 - left.length - right.length)).fill('0'), ...right];
      const b = Buffer.alloc(16);
      for (let i = 0; i < 8; i++) b.writeUInt16BE(parseInt(full[i] || '0', 16), i * 2);
      addrBuf = Buffer.concat([Buffer.from([0x04]), b]);
    } else {
      const h = Buffer.from(targetHost, 'utf8');
      if (h.length > 255) throw new Error('socks5: hostname too long');
      addrBuf = Buffer.concat([Buffer.from([0x03, h.length]), h]);
    }
    const portBuf = Buffer.alloc(2);
    portBuf.writeUInt16BE(targetPort, 0);
    sock.write(Buffer.concat([Buffer.from([0x05, 0x01, 0x00]), addrBuf, portBuf]));

    const reply = await readExact(sock, 4, timeoutMs);
    if (reply[0] !== 0x05 || reply[1] !== 0x00) {
      throw new Error(`socks5: connect failed code=0x${reply[1].toString(16)}`);
    }
    if (reply[3] === 0x01) {
      await readExact(sock, 6, timeoutMs);
    } else if (reply[3] === 0x04) {
      await readExact(sock, 18, timeoutMs);
    } else if (reply[3] === 0x03) {
      const ln = (await readExact(sock, 1, timeoutMs))[0];
      await readExact(sock, ln + 2, timeoutMs);
    } else {
      throw new Error(`socks5: unknown address type 0x${reply[3].toString(16)}`);
    }
    if (!isTargetTls) return sock;
    return await wrapTls(sock, targetHost, timeoutMs);
  } catch (err) {
    sock.destroy();
    throw err;
  }
}

function wrapTls(sock, servername, timeoutMs) {
  return new Promise((resolve, reject) => {
    const tlsSock = tls.connect({
      socket: sock,
      servername: net.isIP(servername) ? undefined : servername,
      ALPNProtocols: ['http/1.1'],
    });
    const timer = setTimeout(() => {
      tlsSock.destroy(new Error('TLS handshake timeout'));
    }, timeoutMs);
    tlsSock.once('secureConnect', () => {
      clearTimeout(timer);
      resolve(tlsSock);
    });
    tlsSock.once('error', (err) => {
      clearTimeout(timer);
      reject(err);
    });
  });
}

function makeAgent(targetScheme, proxy) {
  const isTls = targetScheme === 'https:';
  const AgentCls = isTls ? https.Agent : http.Agent;
  const opts = {
    keepAlive: true,
    keepAliveMsecs: 30000,
    maxSockets: 4,
    maxFreeSockets: 2,
    timeout: 60000,
  };
  if (proxy) {
    opts.createConnection = (connOpts, cb) => {
      const targetHost = connOpts.hostname || connOpts.host;
      const targetPort = Number(connOpts.port || (isTls ? 443 : 80));
      const p = proxy.scheme === 'socks5' || proxy.scheme === 'socks5h'
        ? openSocks5Tunnel(proxy, targetHost, targetPort, isTls, 20000)
        : openHttpProxyTunnel(proxy, targetHost, targetPort, isTls, 20000);
      p.then((s) => cb(null, s), (err) => cb(err));
    };
  }
  return new AgentCls(opts);
}

function getAgent(accountId, proxyUrl, targetScheme) {
  const key = `${accountId || 'anon'}\0${proxyUrl || ''}\0${targetScheme}`;
  let entry = agentCache.get(key);
  if (entry) {
    agentCache.delete(key);
    agentCache.set(key, entry);
    return entry;
  }
  const proxy = normalizeProxy(proxyUrl);
  entry = makeAgent(targetScheme, proxy);
  agentCache.set(key, entry);
  if (agentCache.size > MAX_AGENTS) {
    const oldestKey = agentCache.keys().next().value;
    const oldAgent = agentCache.get(oldestKey);
    agentCache.delete(oldestKey);
    try { oldAgent.destroy(); } catch {}
  }
  return entry;
}

function readAll(stream, limit = 32 * 1024 * 1024) {
  return new Promise((resolve, reject) => {
    const chunks = [];
    let total = 0;
    stream.on('data', (c) => {
      total += c.length;
      if (total > limit) {
        stream.destroy();
        reject(new Error('request body too large'));
        return;
      }
      chunks.push(c);
    });
    stream.on('end', () => resolve(Buffer.concat(chunks, total)));
    stream.on('error', reject);
  });
}

function sendJsonError(res, status, message) {
  if (res.headersSent) {
    res.destroy();
    return;
  }
  const body = Buffer.from(JSON.stringify({ error: message }));
  res.writeHead(status, {
    'Content-Type': 'application/json',
    'Content-Length': String(body.length),
  });
  res.end(body);
}

const server = http.createServer(async (req, res) => {
  if (req.method === 'GET' && req.url === '/health') {
    const out = Buffer.from(JSON.stringify({ ok: true, nodeVersion: process.version }));
    res.writeHead(200, { 'Content-Type': 'application/json', 'Content-Length': String(out.length) });
    res.end(out);
    return;
  }
  if (req.method !== 'POST' || req.url !== '/forward') {
    sendJsonError(res, 404, 'not found');
    return;
  }

  let meta;
  try {
    const metaRaw = req.headers['x-ccp-meta'];
    if (!metaRaw || typeof metaRaw !== 'string') throw new Error('missing x-ccp-meta');
    meta = JSON.parse(Buffer.from(metaRaw, 'base64url').toString('utf8'));
  } catch (err) {
    sendJsonError(res, 400, `invalid meta: ${err.message}`);
    return;
  }

  let bodyBuf;
  try {
    bodyBuf = await readAll(req);
  } catch (err) {
    sendJsonError(res, 400, err.message);
    return;
  }

  let target;
  try {
    target = new URL(meta.url);
  } catch (err) {
    sendJsonError(res, 400, `invalid url: ${err.message}`);
    return;
  }

  const headers = Object.create(null);
  const fetchStyle = Boolean(meta.fetchStyle);
  if (fetchStyle) {
    headers['host'] = target.host;
    headers['connection'] = 'keep-alive';
  }
  if (Array.isArray(meta.headers)) {
    for (const pair of meta.headers) {
      if (Array.isArray(pair) && pair.length === 2 && pair[0]) {
        const k = String(pair[0]);
        if (fetchStyle && (k.toLowerCase() === 'host' || k.toLowerCase() === 'connection' || k.toLowerCase() === 'content-length')) {
          continue;
        }
        headers[k] = String(pair[1]);
      }
    }
  }

  if (meta.gzip && bodyBuf.length > 0) {
    bodyBuf = zlib.gzipSync(bodyBuf);
    headers['Content-Encoding'] = 'gzip';
  }
  if (fetchStyle) {
    const lowerKeys = new Set(Object.keys(headers).map((k) => k.toLowerCase()));
    if (!lowerKeys.has('accept-language')) headers['accept-language'] = '*';
    if (!lowerKeys.has('sec-fetch-mode')) headers['sec-fetch-mode'] = 'cors';
  }
  if (bodyBuf.length > 0 && !Object.keys(headers).some((k) => k.toLowerCase() === 'content-length')) {
    headers[fetchStyle ? 'content-length' : 'Content-Length'] = String(bodyBuf.length);
  }

  const mod = target.protocol === 'https:' ? https : http;
  const timeoutMs = Number(meta.timeoutMs) > 0 ? Number(meta.timeoutMs) : 120000;
  let agent;
  try {
    agent = getAgent(meta.accountId, meta.proxyUrl, target.protocol);
  } catch (err) {
    sendJsonError(res, 400, err.message);
    return;
  }

  let finished = false;
  const upstreamReq = mod.request(
    {
      protocol: target.protocol,
      hostname: target.hostname,
      port: target.port || (target.protocol === 'https:' ? 443 : 80),
      path: target.pathname + target.search,
      method: meta.method || 'POST',
      headers,
      agent,
      timeout: timeoutMs,
    },
    (upstreamRes) => {
      const hdrJson = JSON.stringify(upstreamRes.headers || {});
      res.writeHead(200, {
        'Content-Type': 'application/octet-stream',
        'X-CCP-Status': String(upstreamRes.statusCode || 502),
        'X-CCP-Headers': Buffer.from(hdrJson, 'utf8').toString('base64url'),
      });
      res.flushHeaders();
      upstreamRes.on('error', () => {
        if (!finished) {
          finished = true;
          res.destroy();
        }
      });
      upstreamRes.on('end', () => {
        finished = true;
      });
      upstreamRes.pipe(res);
    },
  );

  upstreamReq.on('timeout', () => {
    upstreamReq.destroy(new Error(`upstream timeout (${timeoutMs}ms)`));
  });

  upstreamReq.on('error', (err) => {
    if (finished) return;
    finished = true;
    sendJsonError(res, 502, err.message || 'upstream error');
  });

  res.on('close', () => {
    if (!finished && !res.writableEnded) {
      finished = true;
      upstreamReq.destroy();
    }
  });

  if (bodyBuf.length > 0) {
    upstreamReq.write(bodyBuf);
  }
  upstreamReq.end();
});

server.on('error', (err) => {
  process.stderr.write(`server error: ${err.message}\n`);
  process.exit(1);
});

try { fs.unlinkSync(sockPath); } catch {}
server.listen(sockPath, () => {
  try { fs.chmodSync(sockPath, 0o600); } catch {}
  process.stdout.write(`READY ${JSON.stringify({ nodeVersion: process.version, socket: sockPath })}\n`);
});

function shutdown() {
  for (const agent of agentCache.values()) {
    try { agent.destroy(); } catch {}
  }
  server.close(() => {
    try { fs.unlinkSync(sockPath); } catch {}
    process.exit(0);
  });
  setTimeout(() => {
    try { fs.unlinkSync(sockPath); } catch {}
    process.exit(0);
  }, 1500).unref();
}

process.on('SIGTERM', shutdown);
process.on('SIGINT', shutdown);
