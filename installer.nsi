; The installer of Nodo Estudio for Windows (NSIS, made by build.sh). It installs for the current user, without asking
; for administrator rights: %LOCALAPPDATA%\Programs\Nodo Estudio, a Start menu entry and a desktop shortcut. The settings
; (%APPDATA%\NodoEstudio) and the recordings are not touched, neither by an update nor by the uninstaller.
Unicode true
!include "MUI2.nsh"

Name "Nodo Estudio"
OutFile "build/nodo-estudio-${VERSION}-setup.exe"
InstallDir "$LOCALAPPDATA\Programs\Nodo Estudio"
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 64
BrandingText "Nodo Estudio ${VERSION}"

VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "Nodo Estudio"
VIAddVersionKey "FileDescription" "Instalador de Nodo Estudio"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "CompanyName" "Nodo"
VIAddVersionKey "LegalCopyright" "GPL-3.0"

!define MUI_ICON "winres/icon.ico"
!define MUI_UNICON "winres/icon.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\bin\64bit\nodo-estudio.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Abrir Nodo Estudio"

!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Spanish"

!define UNINST "Software\Microsoft\Windows\CurrentVersion\Uninstall\NodoEstudio"

; An open studio may be on air: it is never closed from here. Without a window to ask (/S), nothing is done.
!macro waitClosed
  retry:
  FindWindow $0 "webview" "Nodo Estudio"
  IntCmp $0 0 closed
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Nodo Estudio está abierto. Termina la transmisión, ciérralo y pulsa Reintentar." /SD IDCANCEL IDRETRY retry
  SetErrorLevel 2
  Abort
  closed:
!macroend

; The engine's folders are whole ours: an update leaves nothing of the old one.
!macro clean
  RMDir /r "$INSTDIR\bin\64bit"
  RMDir "$INSTDIR\bin"
  RMDir /r "$INSTDIR\obs-plugins\64bit"
  RMDir "$INSTDIR\obs-plugins"
  RMDir /r "$INSTDIR\data\libobs"
  RMDir /r "$INSTDIR\data\obs-plugins"
  RMDir "$INSTDIR\data"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\NOTICE.md"
  Delete "$INSTDIR\LICENCIAS.txt"
!macroend

Section "Nodo Estudio"
  !insertmacro waitClosed
  !insertmacro clean
  SetOutPath "$INSTDIR"
  File /r "build/Nodo Estudio/*"
  WriteUninstaller "$INSTDIR\desinstalar.exe"
  SetOutPath "$INSTDIR\bin\64bit" ; the shortcuts start there
  CreateShortcut "$SMPROGRAMS\Nodo Estudio.lnk" "$INSTDIR\bin\64bit\nodo-estudio.exe"
  CreateShortcut "$DESKTOP\Nodo Estudio.lnk" "$INSTDIR\bin\64bit\nodo-estudio.exe"
  WriteRegStr HKCU "${UNINST}" "DisplayName" "Nodo Estudio"
  WriteRegStr HKCU "${UNINST}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINST}" "Publisher" "Nodo"
  WriteRegStr HKCU "${UNINST}" "DisplayIcon" "$INSTDIR\bin\64bit\nodo-estudio.exe"
  WriteRegStr HKCU "${UNINST}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINST}" "UninstallString" '"$INSTDIR\desinstalar.exe"'
  WriteRegDWORD HKCU "${UNINST}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  !insertmacro waitClosed
  SetOutPath "$TEMP"
  !insertmacro clean
  Delete "$INSTDIR\desinstalar.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\Nodo Estudio.lnk"
  Delete "$DESKTOP\Nodo Estudio.lnk"
  DeleteRegKey HKCU "${UNINST}"
SectionEnd
