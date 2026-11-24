; Instalador de LolTips (Inno Setup 6).
;
; Es la via OPCIONAL de instalacion: el camino principal sigue siendo bajar
; loltips.exe y hacerle doble clic (ADR 0008 y 0015). Este instalador existe
; para quien espera un instalador, y no habilita nada que el .exe suelto no
; haga.
;
; Compilar (despues de construir el binario en bin\loltips.exe):
;   ISCC.exe /DAppVersion=1.2.3 installer\loltips.iss
;
; Deja el instalador en bin\loltips-setup-<version>.exe

#ifndef AppVersion
  #define AppVersion "dev"
#endif

[Setup]
AppId={{4F2B7C51-6E3A-4D2E-9C4B-0A1D7E8F2B30}
AppName=LolTips
AppVersion={#AppVersion}
AppPublisher=LolTips
AppSupportURL=https://github.com/aguss-v/loltips
DefaultDirName={autopf}\LolTips
DefaultGroupName=LolTips
UninstallDisplayIcon={app}\loltips.exe
OutputDir=..\bin
OutputBaseFilename=loltips-setup-{#AppVersion}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
DisableProgramGroupPage=yes

; Sin pedir administrador: con privilegios de usuario, {autopf} pasa a ser
; %LOCALAPPDATA%\Programs. Es lo mismo que hace el .exe suelto —nada fuera de
; la carpeta del usuario— y evita el cartel de UAC, que para este publico es
; una pared.
PrivilegesRequired=lowest

; Windows 10 o posterior, que es lo unico donde se probo.
MinVersion=10.0

[Languages]
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"
Name: "en"; MessagesFile: "compiler:Default.isl"

[CustomMessages]
es.ArranqueGrupo=Al encender la computadora:
en.ArranqueGrupo=When the computer starts:
es.ArranqueTarea=Abrir LolTips al encender la computadora
en.ArranqueTarea=Open LolTips when the computer starts

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

; Destildada a proposito (unchecked). Meterse en el arranque de la PC sin que
; lo pidan es lo que hace el software que no queremos ser; el mismo criterio
; con el que la casilla del panel tambien arranca apagada.
Name: "autostart"; Description: "{cm:ArranqueTarea}"; GroupDescription: "{cm:ArranqueGrupo}"; Flags: unchecked

[Registry]
; La MISMA clave y el MISMO nombre que escribe internal/autostart, y con la
; ruta entre comillas igual que ahi: si no coincidieran, el panel leeria una
; entrada ajena y la casilla diria cualquier cosa.
;
; Si cambia una de las dos puntas, tiene que cambiar la otra:
;   internal/autostart/autostart.go        -> valueName
;   internal/autostart/autostart_windows.go -> runKey
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "LolTips"; ValueData: """{app}\loltips.exe"""; Flags: uninsdeletevalue; Tasks: autostart

[Files]
Source: "..\bin\loltips.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\LolTips"; Filename: "{app}\loltips.exe"
Name: "{group}\{cm:UninstallProgram,LolTips}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\LolTips"; Filename: "{app}\loltips.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\loltips.exe"; Description: "{cm:LaunchProgram,LolTips}"; Flags: nowait postinstall skipifsilent

; La configuracion y la API key NO se tocan al desinstalar: viven en
; %APPDATA%\LolTips y en el Credential Manager, y borrarlas seria perder la key
; de alguien que solo esta actualizando. Se borran desde el panel.

[Code]
// Borra la entrada de arranque al desinstalar, haya salido de la tarea de
// arriba o de la casilla del panel.
//
// El uninsdeletevalue del [Registry] solo cubre el primer caso: esa linea no
// se procesa si la tarea no se tildo, asi que a quien la prendio despues desde
// el panel le quedaria una entrada apuntando a un .exe que ya no existe, y
// Windows intentaria arrancarlo en cada boot sin decir nada.
//
// Es a proposito distinto de la configuracion y la API key, que SI sobreviven
// al desinstalar: esas son tuyas y te sirven si reinstalas. Esto apunta a un
// archivo borrado, asi que dejarlo no es respetar nada, es dejar basura rota.
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usPostUninstall then
    RegDeleteValue(HKEY_CURRENT_USER,
      'Software\Microsoft\Windows\CurrentVersion\Run', 'LolTips');
end;
