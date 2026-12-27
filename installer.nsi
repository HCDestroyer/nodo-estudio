; The installer of Nodo Estudio for Windows (NSIS, made by build.sh). It installs for the current user, without asking
; for administrator rights: %LOCALAPPDATA%\Programs\Nodo Estudio, a Start menu entry and a desktop shortcut. The settings
; (%APPDATA%\NodoEstudio) and the recordings are not touched, neither by an update nor by the uninstaller.
Unicode true
!include "MUI2.nsh"
!include "winres/acceso.nsh"

Name "Nodo Estudio"
OutFile "build/nodo-estudio-${VERSION}-setup.exe"
InstallDir "$LOCALAPPDATA\Programs\Nodo Estudio"
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 64
BrandingText " "

VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "Nodo Estudio"
VIAddVersionKey "FileDescription" "Instalador de Nodo Estudio"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "CompanyName" "HC Destroyer"
VIAddVersionKey "LegalCopyright" "© 2026 HC Destroyer. GPL-3.0"

; The colours of the program (ui/ui.css): a dark room.
!define BACK "0B0C0F"
!define PANEL "1F2228"
!define INK "F3F4F6"
!define SOFT "A9B0BB"
!define MUI_BGCOLOR ${BACK}
!define MUI_TEXTCOLOR ${INK}
!define MUI_DIRECTORYPAGE_BGCOLOR ${PANEL}
!define MUI_DIRECTORYPAGE_TEXTCOLOR ${INK}
!define MUI_INSTFILESPAGE_COLORS "${INK} ${PANEL}"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_RIGHT
!define MUI_HEADERIMAGE_BITMAP "winres/cabecera.bmp"
!define MUI_HEADERIMAGE_UNBITMAP "winres/cabecera.bmp"
!define MUI_WELCOMEFINISHPAGE_BITMAP "winres/lateral.bmp"
!define MUI_CUSTOMFUNCTION_GUIINIT dark
!define MUI_CUSTOMFUNCTION_UNGUIINIT un.dark

!define MUI_ICON "winres/icon.ico"
!define MUI_UNICON "winres/icon.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\bin\64bit\nodo-estudio.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Abrir Nodo Estudio"

!define MUI_PAGE_CUSTOMFUNCTION_SHOW darkPage
!insertmacro MUI_PAGE_DIRECTORY
!define MUI_PAGE_CUSTOMFUNCTION_SHOW darkPage
!insertmacro MUI_PAGE_INSTFILES
!define MUI_PAGE_CUSTOMFUNCTION_SHOW darkFinish
!insertmacro MUI_PAGE_FINISH
!define MUI_PAGE_CUSTOMFUNCTION_SHOW un.darkPage
!insertmacro MUI_UNPAGE_CONFIRM
!define MUI_PAGE_CUSTOMFUNCTION_SHOW un.darkPage
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Spanish"

; Paints a control: its words and what is behind them.
!macro paint PARENT ID FORE
  GetDlgItem $1 ${PARENT} ${ID}
  IntCmp $1 0 +2
  SetCtlColors $1 ${FORE} ${BACK}
!macroend

; Windows draws the buttons and the frames of its dark theme.
!macro darkControl PARENT ID
  GetDlgItem $1 ${PARENT} ${ID}
  System::Call 'uxtheme::SetWindowTheme(p r1, w "DarkMode_Explorer", p 0)'
!macroend

!macro darkFunctions UN
Function ${UN}dark
  System::Call 'uxtheme::#135(i 2)'
  System::Call 'dwmapi::DwmSetWindowAttribute(p $HWNDPARENT, i 20, *i 1, i 4)'
  System::Call 'dwmapi::DwmSetWindowAttribute(p $HWNDPARENT, i 35, *i 0x0F0C0B, i 4)'
  System::Call 'dwmapi::DwmSetWindowAttribute(p $HWNDPARENT, i 34, *i 0x372F2B, i 4)'
  SetCtlColors $HWNDPARENT ${INK} ${BACK}
  !insertmacro darkControl $HWNDPARENT 1
  !insertmacro darkControl $HWNDPARENT 2
  !insertmacro darkControl $HWNDPARENT 3
  GetDlgItem $1 $HWNDPARENT 1028 ; the empty words and the lines
  ShowWindow $1 0
  GetDlgItem $1 $HWNDPARENT 1256
  ShowWindow $1 0
  GetDlgItem $1 $HWNDPARENT 1035
  ShowWindow $1 0
  GetDlgItem $1 $HWNDPARENT 1036
  ShowWindow $1 0
FunctionEnd

Function ${UN}darkPage
  FindWindow $0 "#32770" "" $HWNDPARENT
  SetCtlColors $0 ${INK} ${BACK}
  !insertmacro paint $0 1000 ${INK}
  !insertmacro paint $0 1006 ${INK}
  GetDlgItem $1 $0 1020 ; the frame keeps its black words with a theme
  System::Call 'uxtheme::SetWindowTheme(p r1, w " ", w " ")'
  SetCtlColors $1 ${SOFT} ${BACK}
  !insertmacro paint $0 1023 ${SOFT}
  !insertmacro paint $0 1024 ${SOFT}
  !insertmacro paint $0 1029 ${INK}
  !insertmacro darkControl $0 1001
  !insertmacro darkControl $0 1027
  !insertmacro darkControl $0 1016
  GetDlgItem $1 $0 1004 ; the bar, in lime
  System::Call 'uxtheme::SetWindowTheme(p r1, w " ", w " ")'
  SendMessage $1 0x0409 0 0x3DFFB8
  SendMessage $1 0x2001 0 0x372F2B
FunctionEnd
!macroend
!insertmacro darkFunctions ""
!insertmacro darkFunctions "un."

Function darkFinish
  SetCtlColors $mui.FinishPage.Run ${INK} ${BACK}
  System::Call 'uxtheme::SetWindowTheme(p $mui.FinishPage.Run, w " ", w " ")' ; its words take our colour
FunctionEnd

!define UNINST "Software\Microsoft\Windows\CurrentVersion\Uninstall\NodoEstudio"

; An open studio may be on air: it is never closed from here. Without a window to ask (/S), nothing is done.
!macro waitClosed
  retry:
  System::Call 'kernel32::OpenMutex(i 0x100000, i 0, t "Local\NodoEstudio")p.r0'
  IntCmp $0 0 closed
  System::Call 'kernel32::CloseHandle(p r0)'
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
  Delete "$INSTDIR\AUTORES-OBS.txt"
!macroend

Section "Nodo Estudio"
  !insertmacro waitClosed
  !insertmacro clean
  SetOutPath "$INSTDIR"
  File /r "build/Nodo Estudio/*"
  WriteUninstaller "$INSTDIR\desinstalar.exe"
  SetOutPath "$INSTDIR\bin\64bit" ; the shortcuts start there
  !insertmacro shortcut "$SMPROGRAMS\Nodo Estudio.lnk" "$INSTDIR\bin\64bit\nodo-estudio.exe"
  !insertmacro shortcut "$DESKTOP\Nodo Estudio.lnk" "$INSTDIR\bin\64bit\nodo-estudio.exe"
  WriteRegStr HKCU "${UNINST}" "DisplayName" "Nodo Estudio"
  WriteRegStr HKCU "${UNINST}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINST}" "Publisher" "HC Destroyer"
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
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "NodoEstudio"
SectionEnd
