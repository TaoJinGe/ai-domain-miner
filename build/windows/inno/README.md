# Inno Setup installer

The Windows installer is built with Inno Setup 6.

- `setup.iss` — modern bilingual wizard; default directory `C:\Program Files (x86)\AI Domain Miner`, editable to another drive. Chinese is the default language and English can be selected at startup.
- `wizard-image.bmp` / `wizard-small.bmp` — generated from `build/appicon.png`.
- `ChineseSimplified.isl` — Simplified Chinese messages from
  [kira-96/Inno-Setup-Chinese-Simplified-Translation](https://github.com/kira-96/Inno-Setup-Chinese-Simplified-Translation),
  MIT licensed.

`MicrosoftEdgeWebview2Setup.exe` is downloaded at build time by:

```powershell
wails3 generate webview2bootstrapper -dir build\windows\inno
```

Local build:

```powershell
& "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe" `
  /DMyAppVersion=1.0.33 `
  /DMyArch=x64compatible `
  /DMyArchShort=amd64 `
  setup.iss
```

`MyArch` is `x64compatible` for amd64 and `arm64` for Windows ARM64.
The installer requests administrator rights and grants the installing user
modify rights on the app folder so the signed in-app updater can replace the
executable without an extra UAC prompt.

The app data directory `%APPDATA%\AIDomainMiner` is never removed by the
installer or uninstaller.
