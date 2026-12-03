; AI Domain Miner — modern Inno Setup installer.
; Build with:
;   ISCC.exe /DMyAppVersion=1.0.5 /DMyArch=x64compatible /DMyArchShort=amd64 setup.iss

#define MyAppName "AI 域名挖掘器"
#define MyAppPublisher "AI Domain Miner"
#define MyAppURL "https://github.com/TaoJinGe/ai-domain-miner"
#define MyAppExeName "ai-domain-miner.exe"
#define MyAppId "{{6F4D9E2A-3B7C-4D1E-9A8B-2C5E7F1D4A6B}"

#ifndef MyAppVersion
  #define MyAppVersion "1.0.5"
#endif

#ifndef MyArch
  #define MyArch "x64compatible"
#endif

#ifndef MyArchShort
  #define MyArchShort "amd64"
#endif

#ifndef SourceExe
  #define SourceExe "..\..\..\bin\ai-domain-miner.exe"
#endif

#ifndef MyOutputBase
  #define MyOutputBase "ai-domain-miner-" + MyArchShort + "-installer"
#endif

[Setup]
AppId={#MyAppId}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}/issues
AppUpdatesURL={#MyAppURL}/releases
DefaultDirName={commonpf32}\{#MyAppName}
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
PrivilegesRequired=admin
OutputDir=..\..\..\bin
OutputBaseFilename={#MyOutputBase}
SetupIconFile=..\icon.ico
UninstallDisplayIcon={app}\{#MyAppExeName}
UninstallDisplayName={#MyAppName}
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
WizardSizePercent=110
WizardImageFile=wizard-image.bmp
WizardSmallImageFile=wizard-small.bmp
WizardImageStretch=no
ShowLanguageDialog=no
ArchitecturesAllowed={#MyArch}
ArchitecturesInstallIn64BitMode={#MyArch}
MinVersion=10.0
CloseApplications=yes
RestartApplications=no
VersionInfoVersion={#MyAppVersion}.0
VersionInfoProductVersion={#MyAppVersion}
VersionInfoCompany={#MyAppPublisher}
VersionInfoDescription={#MyAppName} 安装程序
VersionInfoProductName={#MyAppName}

[Languages]
Name: "chinesesimp"; MessagesFile: "ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加任务："; Flags: checkedonce

[Files]
Source: "{#SourceExe}"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: ignoreversion
Source: "MicrosoftEdgeWebview2Setup.exe"; DestDir: "{tmp}"; Flags: deleteafterinstall; Check: WebView2Missing

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Run]
Filename: "{tmp}\MicrosoftEdgeWebview2Setup.exe"; Parameters: "/silent /install"; StatusMsg: "正在安装 WebView2 运行时..."; Flags: waituntilterminated; Check: WebView2Missing
Filename: "{app}\{#MyAppExeName}"; Description: "启动 {#MyAppName}"; Flags: nowait postinstall skipifsilent

[Code]
function WebView2Missing: Boolean;
var
  Version: String;
begin
  Result := True;
  if RegQueryStringValue(HKLM32, 'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}', 'pv', Version) and (Version <> '') then
    Result := False
  else if RegQueryStringValue(HKCU, 'Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}', 'pv', Version) and (Version <> '') then
    Result := False;
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  ResultCode: Integer;
  UserName: String;
begin
  { Program Files is protected. Grant the installing user modify rights on
    the app folder so the signed in-app updater can replace the executable
    without an extra UAC prompt on every update. }
  if CurStep = ssPostInstall then
  begin
    UserName := GetUserNameString;
    Exec(ExpandConstant('{sys}\icacls.exe'),
      '"' + ExpandConstant('{app}') + '" /grant "' + UserName + ':(OI)(CI)M"',
      '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  end;
end;

