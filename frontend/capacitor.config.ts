import type { CapacitorConfig } from '@capacitor/cli';

/**
 * Capacitor wraps the Angular build (webDir) in a native Android app.
 * Build:  npm run build:mobile && npx cap sync android
 * See docs/13-capacitor-android.md.
 */
const config: CapacitorConfig = {
  appId: 'com.locationtelemetry.app',
  appName: 'Location Telemetry',
  webDir: 'dist/frontend/browser',
  server: {
    // App origin becomes http://localhost (instead of https://localhost) so it can
    // call the dev backend over plain HTTP (http://127.0.0.1:4200 via `adb reverse`)
    // without mixed-content blocking. Use https + a real domain for production.
    androidScheme: 'http',
  },
  android: {
    // Required by @capacitor-community/background-geolocation: otherwise
    // location updates stop after ~5 minutes in the background.
    useLegacyBridge: true,
  },
};

export default config;
