[Setup]
AppId=com.stowfolder.home
AppName=STOW Home
AppVersion={#Version}
AppPublisher=STOW Home contributors
AppPublisherURL=https://github.com/alexfoggy/stow-home
DefaultDirName={localappdata}\Programs\STOW Home
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
DisableProgramGroupPage=yes
UninstallDisplayIcon={app}\STOW Home.exe
SetupIconFile=icon.ico
OutputDir=..\dist
OutputBaseFilename=STOW-Home-Windows-x64
Compression=lzma2
WizardStyle=modern
[Files]
Source: "..\dist\STOW Home.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\Notices.txt"; DestDir: "{app}"
Source: "..\LICENSE"; DestDir: "{app}"
Source: "icon.ico"; DestDir: "{app}"
[Icons]
Name: "{userprograms}\STOW Home"; Filename: "{app}\STOW Home.exe"; IconFilename: "{app}\icon.ico"
[Run]
Filename: "{app}\STOW Home.exe"; Description: "Open STOW Home"; Flags: postinstall nowait skipifsilent
