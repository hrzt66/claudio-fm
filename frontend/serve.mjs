import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { dirname, extname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = dirname(fileURLToPath(import.meta.url));
const requestedPort = Number(process.argv[2] || 4173);

const types = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.m4a': 'audio/mp4',
  '.mp3': 'audio/mpeg',
};

function resolvePath(url) {
  const pathname = decodeURIComponent(new URL(url, 'http://localhost').pathname);
  const clean = normalize(pathname === '/' ? '/index.html' : pathname).replace(/^(\.\.[/\\])+/, '');
  return join(root, clean);
}

function listen(port) {
  const server = createServer(async (request, response) => {
    try {
      const filePath = resolvePath(request.url);
      const data = await readFile(filePath);
      response.writeHead(200, {
        'Content-Type': types[extname(filePath)] || 'application/octet-stream',
      });
      response.end(data);
    } catch {
      response.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
      response.end('Not found');
    }
  });

  server.on('error', (error) => {
    if (error.code === 'EADDRINUSE') listen(port + 1);
    else throw error;
  });

  server.listen(port, () => {
    console.log(`Memory FM preview: http://localhost:${port}`);
  });
}

listen(requestedPort);
