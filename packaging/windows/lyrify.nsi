; Instalador mínimo Lyrify (NSIS Unicode) — sin privilegios de admin.
; Compilar: makensis /DVERSION=x.y.z /DSOURCE_DIR=... /DOUTFILE=... lyrify.nsi
;
; Por defecto instala en %LOCALAPPDATA%\Programs\Lyrify

Unicode true
CRCCheck on
SetCompressor /SOLID lzma

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!ifndef SOURCE_DIR
  !error "Pasá /DSOURCE_DIR=ruta (carpeta con lyrify.exe)"
!endif
!ifndef OUTFILE
  !define OUTFILE "Lyrify-Setup.exe"
!endif
!ifndef ICON
  !define ICON "${SOURCE_DIR}/lyrify.ico"
!endif

Name "Lyrify ${VERSION}"
OutFile "${OUTFILE}"
InstallDir "$LOCALAPPDATA\Programs\Lyrify"
InstallDirRegKey HKCU "Software\Lyrify" "InstallDir"
RequestExecutionLevel user
ShowInstDetails show
ShowUninstDetails show

!include "MUI2.nsh"

!define MUI_ABORTWARNING
!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"

!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Spanish"
!insertmacro MUI_LANGUAGE "English"

VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductName" "Lyrify"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileDescription" "Lyrify Setup"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "LegalCopyright" "Copyright (c) 2026 alanjmrt94 — PolyForm Noncommercial 1.0.0"

Section "Lyrify" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  File "${SOURCE_DIR}/lyrify.exe"
  File /nonfatal "${SOURCE_DIR}/README-portable.txt"

  WriteRegStr HKCU "Software\Lyrify" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify" \
    "DisplayName" "Lyrify ${VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify" \
    "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify" \
    "Publisher" "alanjmrt94"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify" \
    "DisplayIcon" "$INSTDIR\lyrify.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify" \
    "UninstallString" "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify" \
    "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify" \
    "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify" \
    "NoRepair" 1

  WriteUninstaller "$INSTDIR\Uninstall.exe"

  CreateDirectory "$SMPROGRAMS\Lyrify"
  CreateShortCut "$SMPROGRAMS\Lyrify\Lyrify.lnk" "$INSTDIR\lyrify.exe" "" "$INSTDIR\lyrify.exe" 0
  CreateShortCut "$SMPROGRAMS\Lyrify\Desinstalar Lyrify.lnk" "$INSTDIR\Uninstall.exe"
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\lyrify.exe"
  Delete "$INSTDIR\README-portable.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"

  Delete "$SMPROGRAMS\Lyrify\Lyrify.lnk"
  Delete "$SMPROGRAMS\Lyrify\Desinstalar Lyrify.lnk"
  RMDir "$SMPROGRAMS\Lyrify"

  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Lyrify"
  DeleteRegKey HKCU "Software\Lyrify"
SectionEnd
