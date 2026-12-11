# 14 · Deploying to Ubuntu (binary + nginx + systemd)

Alternative to Docker: run the Go binary as a systemd service behind nginx with TLS.

## 1. Build a static Linux binary (on your machine)
```bash
cd backend
make build-linux        # CGO_ENABLED=0 GOOS=linux GOARCH=amd64 → bin/location-telemetry-api-linux-amd64
```
`CGO_ENABLED=0` gives a fully static binary with no glibc dependency, so it runs on any Linux.

## 2. Build the web app
```bash
cd frontend && npm ci && npm run build      # → dist/frontend/browser
```

## 3. Copy to the server
```bash
scp backend/bin/location-telemetry-api-linux-amd64 user@server:/tmp/api
scp -r frontend/dist/frontend/browser user@server:/tmp/web
scp deploy/nginx.conf deploy/location-telemetry.service user@server:/tmp/
```

## 4. Server setup
```bash
sudo apt update && sudo apt install -y nginx certbot python3-certbot-nginx

# app user + files
sudo useradd --system --no-create-home --shell /usr/sbin/nologin lt
sudo mkdir -p /opt/location-telemetry /var/www/location-telemetry
sudo mv /tmp/api /opt/location-telemetry/api && sudo chmod +x /opt/location-telemetry/api
sudo cp -r /tmp/web/* /var/www/location-telemetry/
sudo nano /opt/location-telemetry/.env          # MONGODB_URI, JWT_SECRET, CORS_ALLOWED_ORIGINS=https://example.com
sudo chown -R lt:lt /opt/location-telemetry && sudo chmod 600 /opt/location-telemetry/.env

# systemd
sudo cp /tmp/location-telemetry.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now location-telemetry
curl http://127.0.0.1:8080/api/health

# nginx + TLS
sudo cp /tmp/nginx.conf /etc/nginx/sites-available/location-telemetry   # edit example.com
sudo ln -s /etc/nginx/sites-available/location-telemetry /etc/nginx/sites-enabled/
sudo rm -f /etc/nginx/sites-enabled/default
sudo certbot --nginx -d example.com            # obtains certs, edits paths
sudo nginx -t && sudo systemctl reload nginx
```

## 5. MongoDB Atlas
Add the server's public IP to Atlas **Network Access**.

## 6. Mobile app against production
`environment.mobile.ts` → `apiBaseUrl: 'https://example.com/api'`, `wsUrl: 'wss://example.com/ws'`;
remove `android:usesCleartextTraffic` from the manifest; build a release APK/AAB in Android Studio
(signing key required for Play Store).

## Operations
| Task | Command |
|---|---|
| Logs | `journalctl -u location-telemetry -f` |
| Restart | `sudo systemctl restart location-telemetry` |
| Deploy new version | copy binary → `systemctl restart` (graceful shutdown drains requests; clients reconnect via backoff) |
| Firewall | `sudo ufw allow 'Nginx Full' && sudo ufw allow OpenSSH && sudo ufw enable` |

## Files
- `deploy/nginx.conf`: HTTP→HTTPS redirect, TLS, HSTS, SPA, `/api` proxy, `/ws` upgrade proxy.
- `deploy/location-telemetry.service`: non-root user, `EnvironmentFile`, restart on failure, hardening flags.
