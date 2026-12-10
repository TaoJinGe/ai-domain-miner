; AI Domain Miner — modern Inno Setup installer.
; Build with:
;   ISCC.exe /DMyAppVersion=1.0.45 /DMyArch=x64compatible /DMyArchShort=amd64 setup.iss

#define MyAppName "AI 域名挖掘器"
#define MyAppPublisher "AI Domain Miner"
#define MyAppURL "https://github.com/TaoJinGe/ai-domain-miner"
#define MyAppExeName "ai-domain-miner.exe"
#define MyAppId "{{6F4D9E2A-3B7C-4D1E-9A8B-2C5E7F1D4A6B}"

#ifndef MyAppVersion
  #define MyAppVersion "1.0.45"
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
DefaultDirName={commonpf32}\AI Domain Miner
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
PrivilegesRequired=admin
UsePreviousAppDir=no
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
ShowLanguageDialog=yes
LanguageDetectionMethod=none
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
Name: "english"; MessagesFile: "compiler:Default.isl"

[CustomMessages]
chinesesimp.AdditionalIcons=附加任务：
chinesesimp.CreateDesktopIcon=创建桌面快捷方式
chinesesimp.LaunchApp=启动 AI 域名挖掘器
chinesesimp.InstallingWebView2=正在安装 WebView2 运行时...
english.AdditionalIcons=Additional tasks:
english.CreateDesktopIcon=Create a desktop shortcut
english.LaunchApp=Launch AI Domain Miner
english.InstallingWebView2=Installing WebView2 Runtime...

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: checkedonce

[Files]
Source: "{#SourceExe}"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: ignoreversion
Source: "MicrosoftEdgeWebview2Setup.exe"; DestDir: "{tmp}"; Flags: deleteafterinstall; Check: WebView2Missing

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Run]
Filename: "{tmp}\MicrosoftEdgeWebview2Setup.exe"; Parameters: "/silent /install"; StatusMsg: "{cm:InstallingWebView2}"; Flags: waituntilterminated; Check: WebView2Missing
Filename: "{app}\{#MyAppExeName}"; Description: "{cm:LaunchApp}"; Flags: nowait postinstall skipifsilent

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

{ ---- Drive picker on the destination page -------------------------------- }

var
  DriveCombo: TNewComboBox;
  DriveSync: Boolean;

function InstallPathSuffix: String;
var
  Base: String;
begin
  { commonpf32 resolves to C:\Program Files (x86) on 64-bit Windows. }
  Base := ExpandConstant('{commonpf32}');
  Result := Copy(Base, 3, Length(Base) - 2);
  if Result = '' then
    Result := '\Program Files (x86)';
end;

procedure DriveComboChanged(Sender: TObject);
var
  Drive: String;
begin
  if DriveSync then
    Exit;
  if DriveCombo.ItemIndex < 0 then
    Exit;
  Drive := DriveCombo.Items[DriveCombo.ItemIndex];
  WizardForm.DirEdit.Text := Drive + InstallPathSuffix + '\AI Domain Miner';
end;

procedure InitializeWizard;
var
  I: Integer;
  Root: String;
begin
  DriveCombo := TNewComboBox.Create(WizardForm);
  DriveCombo.Parent := WizardForm.SelectDirPage;
  DriveCombo.Style := csDropDownList;
  DriveCombo.Top := WizardForm.DirEdit.Top;
  DriveCombo.Height := WizardForm.DirEdit.Height;
  DriveCombo.Width := ScaleX(84);
  { Make room at the right edge of the path box, before the Browse button. }
  WizardForm.DirEdit.Width := WizardForm.DirEdit.Width - ScaleX(92);
  DriveCombo.Left := WizardForm.DirEdit.Left + WizardForm.DirEdit.Width + ScaleX(4);
  DriveCombo.ShowHint := True;
  DriveCombo.Hint := '选择安装磁盘；目录仍为 Program Files (x86)\AI Domain Miner';

  for I := Ord('C') to Ord('Z') do
  begin
    Root := Chr(I) + ':\';
    if DirExists(Root) then
      DriveCombo.Items.Add(Chr(I) + ':');
  end;

  DriveCombo.OnChange := @DriveComboChanged;
end;

procedure CurPageChanged(CurPageID: Integer);
var
  Drive: String;
  Index: Integer;
begin
  if CurPageID <> wpSelectDir then
    Exit;
  Drive := Uppercase(Copy(WizardForm.DirEdit.Text, 1, 2));
  Index := DriveCombo.Items.IndexOf(Drive);
  if Index < 0 then
    Exit;
  DriveSync := True;
  DriveCombo.ItemIndex := Index;
  DriveSync := False;
end;

