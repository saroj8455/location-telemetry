# 13 · Capacitor and Android (real-phone testing)

## What Capacitor does
Capacitor packages the Angular build (`dist/frontend/browser`) inside a native Android
app with a WebView, and exposes native APIs (GPS, notifications, app lifecycle) to
JavaScript through **plugins**. One codebase runs as the web app and the mobile app.

| Plugin | Used for |
|---|---|
| `@capacitor/core` | `Capacitor.isNativePlatform()`, `CapacitorHttp` (native HTTP), `registerPlugin` |
| `@capacitor/geolocation` | GPS in the browser + one-off position to centre the map |
| `@capacitor-community/background-geolocation` | GPS that keeps running in background (foreground service + notification) |
| `@capacitor/app` | `appStateChange`: foreground/background → choose WS or HTTP |
| `@capacitor/local-notifications` | Ask for `POST_NOTIFICATIONS` (Android 13+) so the tracking notification shows |

## Background tracking: how it works and its limits
- Android suspends background apps, and the WebSocket dies after a while.
- The background-geolocation plugin starts a **foreground service** of type `location`. A persistent
  notification ("Sharing your live location") keeps the process alive, and GPS callbacks continue
  with the screen off.
- `LocationService` sends each fix over the WebSocket when the app is in the foreground and connected.
  Otherwise it sends `POST /api/location/ping` via **`CapacitorHttp`** (native networking), because
  Android throttles WebView network calls after ~5 min in the background.
- `android.useLegacyBridge: true` (capacitor.config.ts) is required by the plugin. Without it,
  updates stop after ~5 minutes in the background.
- Throttle: send at most one fix every 3 s unless the device moved at least 5 m (saves battery and data).
- iOS would need `npx cap add ios` on macOS plus background-mode entitlements (not done).

## Networking from the phone to your PC
The app runs at `http://localhost` inside the WebView (`androidScheme: 'http'`).
To reach Docker on the PC over USB we use **adb reverse**:
```
phone 127.0.0.1:4200  ──USB──►  PC localhost:4200 (nginx) ──► /api, /ws → Go backend
```
`environment.mobile.ts` therefore uses `http://127.0.0.1:4200/api` and `ws://127.0.0.1:4200/ws`.
- **Why not `localhost:4200`?** Capacitor's Android local server intercepts every request whose host
  is `localhost` (it ignores the port) and would answer API calls with the app's own files.
- `android:usesCleartextTraffic="true"` in the manifest allows plain HTTP. **Dev only**; production
  should use `https://` / `wss://` and remove it.
- Same Wi-Fi instead of USB: set the URLs to your PC's LAN IP (`http://192.168.x.x:4200`) and allow
  port 4200 in Windows Firewall.

## One-time phone setup (Pixel 6a)
1. Settings → About phone → tap **Build number** 7 times (developer mode).
2. Settings → System → Developer options → **USB debugging** ON.
3. Connect the USB cable, unlock the phone, and accept **"Allow USB debugging?"** (tick *Always allow*).
4. Check: `adb devices` should list the phone as `device` (not `unauthorized`).

## Run on the phone
```powershell
docker compose up -d --build            # backend + nginx on :4200
cd frontend
npm run android:run                     # ng build (mobile) → cap sync → gradle → adb reverse → install → launch
```
Other scripts:
| Command | Does |
|---|---|
| `npm run android:reinstall` | adb reverse + reinstall the last APK + launch (no rebuild) |
| `npm run android:browser` | adb reverse + open `http://localhost:4200/map` in phone Chrome (web version) |

`adb reverse` is lost when the cable is unplugged or adb restarts, so re-run `android:reinstall` (or
`adb reverse tcp:4200 tcp:4200`).

On first "Share my location" the app asks for **location** ("While using the app", precise) and
**notifications**. Allow both.

## Test scenarios
1. **Live tracking**: phone shares location, PC browser on http://localhost:4200/map shows the marker
   moving. The device list shows `via ws`.
2. **Background**: press Home or lock the phone and walk around. The notification stays, the PC map keeps
   updating, and the list shows `via http` (the CapacitorHttp ping).
3. **Chat**: log in as another user on the PC, both in `#general`, and messages appear instantly both ways.
4. **Reconnect**: `docker compose restart backend`. The toolbar dot turns amber, then green; rooms and
   watch are restored automatically.

## Debugging
- **Logs**: `adb logcat -s Capacitor/Console:* Capacitor:*`
- **WebView DevTools**: on the PC open `chrome://inspect/#devices` → *inspect* the app's WebView
  (console, network, WebSocket frames).
- **Backend**: `docker compose logs -f backend`

## Build requirements
- Android SDK (compileSdk 35), JDK **21** (Capacitor 7 / AGP 8.7). The run script sets
  `JAVA_HOME` to JDK 21 for its own process if your default is older.
- Rebuild after any web change: `npm run android:run` (it runs `ng build` + `cap sync`).
- Native project lives in `frontend/android/` (committed; build outputs are git-ignored).
