# wire-pod for Android and Windows

The Android and Windows apps, built from the wire-pod source in this repository. Every release has them:
`WirePod-android.apk`, `WirePodInstaller.exe` and `wire-pod-win-amd64.zip` (which the installer downloads).

Based on [WirePod](https://github.com/kercre123/WirePod) by kercre123, used with permission.

- `android/build.sh <version>` builds and signs the Android app.
- `windows/build.sh <version>` builds the Windows app and its installer.

GitHub builds them in `.github/workflows/build.yml`. For a test build, run that workflow by hand with a version number.
