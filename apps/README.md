# wire-pod for Android, Windows and Mac

The Android, Windows and Mac apps, built from the wire-pod source in this repository. Every release has them:
`WirePod-android.apk`, `WirePodInstaller.exe`, `wire-pod-win-amd64.zip` (which the installer downloads) and `WirePod-mac.dmg`.

Based on [WirePod](https://github.com/kercre123/WirePod) by kercre123, used with permission.

- `android/build.sh <version>` builds and signs the Android app.
- `windows/build.sh <version>` builds the Windows app and its installer.
- `macos/build.sh <version>` builds the Mac app, on a Mac.

GitHub builds them in `.github/workflows/build.yml`. For a test build, run that workflow by hand with a version number.
