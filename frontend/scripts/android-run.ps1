<#
.SYNOPSIS
  Build the Angular app for Capacitor, build the debug APK, install it on a
  USB-connected Android phone and launch it.

.DESCRIPTION
  Prerequisites (see docs/13-capacitor-android.md):
    - Docker stack running:  docker compose up -d --build   (serves :4200)
    - Phone: Developer options -> USB debugging ON, connected, "Allow USB debugging" accepted
    - Android SDK (ANDROID_HOME) + JDK 21

  `adb reverse tcp:4200 tcp:4200` makes the phone's 127.0.0.1:4200 reach the PC's
  nginx, which serves /api and /ws. That's why environment.mobile.ts uses 127.0.0.1:4200.

.PARAMETER SkipBuild
  Only reinstall/launch the last built APK.

.PARAMETER Browser
  Skip the native app: open http://localhost:4200 in the phone's Chrome instead
  (localhost counts as a secure context, so browser geolocation works).

.EXAMPLE
  pwsh -File scripts/android-run.ps1
  pwsh -File scripts/android-run.ps1 -SkipBuild
  pwsh -File scripts/android-run.ps1 -Browser
#>
param(
  [switch]$SkipBuild,
  [switch]$Browser
)

$ErrorActionPreference = 'Stop'
$frontend = Split-Path -Parent $PSScriptRoot
$appId = 'com.locationtelemetry.app'

function Write-Step($msg) { Write-Host "`n==> $msg" -ForegroundColor Cyan }

# ---- adb ----
$adb = if ($env:ANDROID_HOME) { Join-Path $env:ANDROID_HOME 'platform-tools\adb.exe' } else { 'adb' }
if (-not (Test-Path $adb) -and -not (Get-Command adb -ErrorAction SilentlyContinue)) {
  throw 'adb not found. Install Android SDK platform-tools and set ANDROID_HOME.'
}

Write-Step 'Checking connected devices'
$devices = & $adb devices | Select-Object -Skip 1 | Where-Object { $_ -match '\tdevice$' }
if (-not $devices) {
  & $adb devices
  throw 'No authorised device. Enable USB debugging, connect the phone and accept the RSA prompt.'
}
$devices | ForEach-Object { Write-Host "  $_" }

Write-Step 'Checking the Docker stack on http://localhost:4200'
try {
  Invoke-RestMethod -Uri 'http://localhost:4200/api/health' -TimeoutSec 5 | Out-Null
  Write-Host '  backend reachable through nginx'
} catch {
  Write-Warning 'http://localhost:4200/api/health is not responding. Run: docker compose up -d --build'
}

Write-Step 'adb reverse tcp:4200 -> PC:4200'
& $adb reverse tcp:4200 tcp:4200 | Out-Null
& $adb reverse --list

if ($Browser) {
  Write-Step 'Opening http://localhost:4200 in the phone browser'
  & $adb shell am start -a android.intent.action.VIEW -d 'http://localhost:4200/map' | Out-Null
  return
}

if (-not $SkipBuild) {
  # Capacitor 7 / AGP 8.7 need JDK 21. Use it for this process only.
  $jdk = @(
    (Get-ChildItem 'C:\Program Files\Eclipse Adoptium' -Directory -Filter 'jdk-21*' -ErrorAction SilentlyContinue | Select-Object -First 1).FullName,
    'C:\Program Files\Android\Android Studio\jbr',
    'C:\Program Files\Java\jdk-21'
  ) | Where-Object { $_ -and (Test-Path (Join-Path $_ 'bin\java.exe')) } | Select-Object -First 1
  if ($jdk) { $env:JAVA_HOME = $jdk; Write-Host "  JAVA_HOME=$jdk" } else { Write-Warning 'JDK 21 not found; using current JAVA_HOME' }

  Push-Location $frontend
  try {
    Write-Step 'Angular build (mobile configuration)'
    npx ng build --configuration mobile
    if ($LASTEXITCODE) { throw 'ng build failed' }

    Write-Step 'Capacitor sync'
    npx cap sync android
    if ($LASTEXITCODE) { throw 'cap sync failed' }

    Write-Step 'Gradle assembleDebug'
    Push-Location android
    try { .\gradlew.bat assembleDebug --console=plain; if ($LASTEXITCODE) { throw 'gradle build failed' } }
    finally { Pop-Location }
  } finally { Pop-Location }
}

$apk = Join-Path $frontend 'android\app\build\outputs\apk\debug\app-debug.apk'
if (-not (Test-Path $apk)) { throw "APK not found: $apk" }

Write-Step 'Installing APK'
& $adb install -r $apk
if ($LASTEXITCODE) { throw 'adb install failed' }

Write-Step 'Launching app'
& $adb shell am start -n "$appId/.MainActivity" | Out-Null

Write-Host "`nDone. Logs:  $adb logcat -s Capacitor/Console:* Capacitor:* BackgroundGeolocation:*" -ForegroundColor Green
