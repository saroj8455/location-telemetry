// Capacitor (Android) build: `ng build --configuration mobile`.
//
// The app runs from http://localhost inside the WebView, so it needs ABSOLUTE
// URLs to reach the backend. For USB testing we use `adb reverse tcp:4200 tcp:4200`,
// which maps the phone's 127.0.0.1:4200 to the PC's nginx (Docker).
//
// Why 127.0.0.1 and not localhost? Capacitor's Android local server intercepts
// every request whose host is "localhost" (ignoring the port) and would serve
// the app's own files instead of calling the API.
//
// Other options:
//   Same Wi-Fi:   'http://192.168.x.x:4200/api'   (PC LAN IP; allow port 4200 in the firewall)
//   Production:   'https://example.com/api' and 'wss://example.com/ws'
export const environment = {
  production: true,
  apiBaseUrl: 'http://127.0.0.1:4200/api',
  wsUrl: 'ws://127.0.0.1:4200/ws',
};
