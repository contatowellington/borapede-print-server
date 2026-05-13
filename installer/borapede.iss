#define MyAppName    "BoraPede Assistente de Impressao"
#define MyAppVersion "1.2.0"
#define MyAppPublisher "BoraPede"
#define MyAppExeName "BoraPede.PrintAgent.exe"

[Setup]
AppId={{8FDF02C1-2F93-487D-B851-B07C2A1AC8E8}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
SetupIconFile=..\borapede.ico
DefaultDirName={autopf}\BoraPede\Assistente de Impressao
UsePreviousAppDir=no
DefaultGroupName=BoraPede
DisableProgramGroupPage=yes
OutputDir=Output
OutputBaseFilename=BoraPede-PrintServer-Setup-v{#MyAppVersion}
Compression=lzma
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=admin
ArchitecturesInstallIn64BitMode=x64
UninstallDisplayIcon={app}\{#MyAppExeName}

[Languages]
Name: "brazilianportuguese"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"

[Tasks]
Name: "desktopicon"; Description: "Criar atalho na area de trabalho"; GroupDescription: "Atalhos:"; Flags: unchecked

[Files]
; Executável compilado pelo go build
Source: "..\BoraPede.PrintAgent.exe"; DestDir: "{app}"; Flags: ignoreversion
; Ícone necessário para a bandeja do sistema
Source: "..\borapede.ico"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\BoraPede Assistente de Impressao"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\BoraPede Assistente de Impressao"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "Abrir BoraPede Assistente de Impressao"; Flags: nowait postinstall skipifsilent

[UninstallDelete]
Type: filesandordirs; Name: "{userappdata}\BoraPede\PrintAgent"
