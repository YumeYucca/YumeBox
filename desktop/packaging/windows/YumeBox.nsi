Unicode true
ManifestDPIAware true
ManifestDPIAwareness PerMonitorV2
; Allow random access to wizard plug-ins and maintenance files without
; decompressing the program, kernel and Geo databases first.
SetCompressor lzma
Name "${PRODUCT}"
OutFile "${OUTPUT}"
VIProductVersion "${VERSION}.${VERSION_CODE}"
VIAddVersionKey "ProductName" "${PRODUCT}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}.${VERSION_CODE}"
VIAddVersionKey "FileDescription" "${PRODUCT} ${VERSION} (${ARCH})"
VIAddVersionKey "LegalCopyright" "Copyright YumeYucca"

!include "${STAGE}\payload.nsh"
!include MUI2.nsh
!include x64.nsh
!include FileFunc.nsh
!include nsDialogs.nsh
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${IDENTIFIER}"
!define MULTIUSER_MUI
!define MULTIUSER_EXECUTIONLEVEL Highest
!define MULTIUSER_USE_PROGRAMFILES64
!define MULTIUSER_INSTALLMODE_INSTDIR "${PRODUCT}"
!define MULTIUSER_INSTALLMODE_COMMANDLINE
!define MULTIUSER_INSTALLMODEPAGE_SHOWUSERNAME
!define MULTIUSER_INSTALLMODE_DEFAULT_REGISTRY_KEY "${KEY}"
!define MULTIUSER_INSTALLMODE_DEFAULT_REGISTRY_VALUENAME "CurrentUser"
!define MULTIUSER_INSTALLMODE_FUNCTION ReadInstallState
!include MultiUser.nsh

Var Passive
Var Updating
Var NoShortcut
Var PreviousDir
Var PreviousVersion
Var InnoDir
Var Choice
Var Compare
Var Radio
Var PathCheckbox
Var AddToPath
Var DataCheckbox
Var DeleteData
Var MaintenanceMode
Var Destination
Var ResultTitle
Var ResultSubtitle

!define MUI_ICON "YumeBox.ico"
!define MUI_UNICON "YumeBox.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "sidebar.bmp"
!define MUI_LANGDLL_REGISTRY_ROOT HKCU
!define MUI_LANGDLL_REGISTRY_KEY "Software\YumeYucca\${PRODUCT}"
!define MUI_LANGDLL_REGISTRY_VALUENAME "Installer Language"
!define MUI_LANGDLL_WINDOWTITLE "${PRODUCT}"
!define MUI_LANGDLL_INFO "安装语言 / Language"
!define MUI_LANGDLL_ALLLANGUAGES

!define MUI_PAGE_CUSTOMFUNCTION_PRE SkipPassive
!insertmacro MUI_PAGE_WELCOME
!define MUI_PAGE_CUSTOMFUNCTION_PRE SkipPassive
!insertmacro MUI_PAGE_LICENSE "..\..\LICENSE"
!define MUI_PAGE_CUSTOMFUNCTION_PRE SkipPassive
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE CheckScope
!insertmacro MULTIUSER_PAGE_INSTALLMODE
Page custom MaintenancePage MaintenanceLeave
Page custom Confirm ConfirmLeave
!define MUI_PAGE_CUSTOMFUNCTION_PRE SkipInstallPage
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE ValidateDirectory
!insertmacro MUI_PAGE_DIRECTORY
Page custom PathPage PathLeave
!define MUI_PAGE_CUSTOMFUNCTION_SHOW ProgressHeader
!define MUI_INSTFILESPAGE_FINISHHEADER_TEXT "$ResultTitle"
!define MUI_INSTFILESPAGE_FINISHHEADER_SUBTEXT "$ResultSubtitle"
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_NOAUTOCLOSE
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION Launch
!define MUI_FINISHPAGE_SHOWREADME
!define MUI_FINISHPAGE_SHOWREADME_TEXT "$(Desktop)"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION DesktopShortcut
!define MUI_PAGE_CUSTOMFUNCTION_PRE SkipInstallPage
!insertmacro MUI_PAGE_FINISH

UninstPage custom un.Confirm un.ConfirmLeave
!insertmacro MUI_UNPAGE_INSTFILES
!include languages.nsh
!include maintenance.nsh
!include processes.nsh

!macro ReadSwitch name dest
  ClearErrors
  ${GetOptions} $CMDLINE "${name}" $0
  ${IfNot} ${Errors}
    StrCpy ${dest} 1
  ${EndIf}
!macroend

Function .onInit
  SetRegView 64
  !insertmacro ReadSwitch /P $Passive
  !insertmacro ReadSwitch /UPDATE $Updating
  !insertmacro ReadSwitch /NS $NoShortcut
  StrCpy $LANGUAGE ${LANG_SIMPCHINESE}
  ${If} $Passive != 1
  ${AndIfNot} ${Silent}
    !insertmacro MUI_LANGDLL_DISPLAY
  ${EndIf}
  !if "${ARCH}" == "arm64"
    ${IfNot} ${IsNativeARM64}
  !else
    ${IfNot} ${RunningX64}
  !endif
    MessageBox MB_ICONSTOP|MB_OK "$(WrongArch)" /SD IDOK
    Abort
  ${EndIf}
  !insertmacro MULTIUSER_INIT
FunctionEnd

Function SkipPassive
  ${IfThen} $Passive == 1 ${|} Abort ${|}
FunctionEnd

Function PathPage
  Call SkipInstallPage
  ${IfThen} $Updating == 1 ${|} Abort ${|}
  !insertmacro MUI_HEADER_TEXT "$(Options)" "${PRODUCT}"
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 28u "$(PathHint)"
  Pop $0
  ${NSD_CreateCheckbox} 0 36u 100% 20u "$(PathOption)"
  Pop $PathCheckbox
  ${NSD_SetState} $PathCheckbox $AddToPath
  nsDialogs::Show
FunctionEnd

Function PathLeave
  ${NSD_GetState} $PathCheckbox $AddToPath
FunctionEnd

Function DesktopShortcut
  ${If} $NoShortcut != 1
  ${AndIf} $Updating != 1
    CreateShortCut "$DESKTOP\${PRODUCT}.lnk" "$INSTDIR\${PRODUCT}.exe"
  ${EndIf}
FunctionEnd

Function Launch
  nsis_tauri_utils::RunAsUser "$INSTDIR\${PRODUCT}.exe" ""
  Pop $0
FunctionEnd

Function .onInstSuccess
  ${If} $MaintenanceMode == "remove"
    ; MUI saves the language again when leaving the install progress page.
    ${If} $DeleteData == ${BST_CHECKED}
      DeleteRegValue HKCU "${MUI_LANGDLL_REGISTRY_KEY}" "${MUI_LANGDLL_REGISTRY_VALUENAME}"
      DeleteRegKey /ifempty HKCU "${MUI_LANGDLL_REGISTRY_KEY}"
    ${EndIf}
    Return
  ${EndIf}
  ${If} $Passive == 1
  ${OrIf} ${Silent}
    ClearErrors
    ${GetOptions} $CMDLINE "/R" $0
    ${IfNot} ${Errors}
      ${GetOptions} $CMDLINE "/ARGS" $0
      nsis_tauri_utils::RunAsUser "$INSTDIR\${PRODUCT}.exe" "$0"
      Pop $0
    ${EndIf}
  ${EndIf}
FunctionEnd

Function un.onInit
  SetRegView 64
  !insertmacro MULTIUSER_UNINIT
  !insertmacro ReadSwitch /P $Passive
  !insertmacro ReadSwitch /UPDATE $Updating
  StrCpy $LANGUAGE ${LANG_SIMPCHINESE}
  ${If} $Passive != 1
    !insertmacro MUI_UNGETLANGUAGE
  ${EndIf}
  ReadRegStr $0 SHCTX "${KEY}" "InstallLocation"
  ${If} $0 != $INSTDIR
    Abort "$(Failed)"
  ${EndIf}
FunctionEnd

!macro RemovalPage prefix
Function ${prefix}Confirm
  !if "${prefix}" == ""
    ${IfThen} $MaintenanceMode != "remove" ${|} Abort ${|}
    ; Inno has its own confirmation dialog and always keeps personal data.
    ${IfThen} $InnoDir != "" ${|} Abort ${|}
  !endif
  ${If} $Passive == 1
  ${OrIf} $Updating == 1
    Abort
  ${EndIf}
  !insertmacro MUI_HEADER_TEXT "$(RemoveOnly)" "${PRODUCT} ${VERSION}"
  nsDialogs::Create 1018
  Pop $0
  GetDlgItem $0 $HWNDPARENT 1
  ${NSD_SetText} $0 "$(^UninstallBtn)"
  ${NSD_CreateLabel} 0 0 100% 18u "$(ConfirmRemove)"
  Pop $0
  ${NSD_CreateLabel} 0 20u 100% 30u "$INSTDIR"
  Pop $0
  ${NSD_CreateCheckbox} 0 58u 100% 28u "$(DeleteData)"
  Pop $DataCheckbox
  nsDialogs::Show
FunctionEnd

Function ${prefix}ConfirmLeave
  ${NSD_GetState} $DataCheckbox $DeleteData
FunctionEnd
!macroend
!insertmacro RemovalPage ""
!insertmacro RemovalPage "un."

; Reuse the same vetted removal code in setup and uninstall.exe. Neither
; maintenance option needs to extract or launch a second NSIS wizard.
!macro RemoveInstallation
  ${If} $Updating != 1
    !insertmacro Integrate Uninstall
  ${EndIf}
  SetOutPath "$TEMP"
  !insertmacro RemovePayload
  ${If} ${FileExists} "$INSTDIR\${PRODUCT}.exe"
  ${OrIf} ${FileExists} "$INSTDIR\mihomo-alpha.exe"
    Abort "$(Failed) $INSTDIR"
  ${EndIf}
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  ${If} $Updating != 1
    DeleteRegKey SHCTX "${KEY}"
    ${If} $DeleteData == ${BST_CHECKED}
      SetShellVarContext current
      ${If} ${FileExists} "$APPDATA\${PRODUCT}\yumebox.db"
        RMDir /r "$APPDATA\${PRODUCT}"
      ${EndIf}
      DeleteRegValue HKCU "${MUI_LANGDLL_REGISTRY_KEY}" "${MUI_LANGDLL_REGISTRY_VALUENAME}"
      DeleteRegKey /ifempty HKCU "${MUI_LANGDLL_REGISTRY_KEY}"
    ${EndIf}
  ${EndIf}
!macroend

Section Install
  Call CheckScope
  Call ValidateDirectory
  StrCpy $Destination $INSTDIR
  ${If} $MaintenanceMode != ""
    ; Validate both locations before removing anything on a directory change.
    ${If} $InnoDir != ""
      StrCpy $INSTDIR $InnoDir
    ${Else}
      StrCpy $INSTDIR $PreviousDir
      ReadRegStr $0 SHCTX "${KEY}" "InstallLocation"
      ${If} $INSTDIR == ""
      ${OrIf} $0 != $INSTDIR
        Abort "$(Failed) $INSTDIR"
      ${EndIf}
    ${EndIf}
    ${If} $MaintenanceMode == "replace"
    ${AndIf} $Destination != $INSTDIR
      Push $INSTDIR
      StrCpy $INSTDIR $Destination
      Call CloseRunningApps
      Pop $INSTDIR
    ${EndIf}
    DetailPrint "$(RemoveOnly)"
    Call CloseRunningApps
    ${If} $InnoDir != ""
      Call RemoveInno
    ${Else}
      Delete "$INSTDIR\geo\country.mmdb"
      !insertmacro RemoveInstallation
    ${EndIf}
    ${IfThen} $MaintenanceMode == "remove" ${|} Return ${|}
    StrCpy $INSTDIR $Destination
  ${Else}
    Call CloseRunningApps
    ${If} $INSTDIR == $PreviousDir
      Delete "$INSTDIR\geo\country.mmdb"
    ${EndIf}
  ${EndIf}
  !insertmacro InstallPayload
  SetOutPath "$INSTDIR"
  ClearErrors
  WriteUninstaller "$INSTDIR\uninstall.exe"
  WriteRegStr SHCTX "${KEY}" "DisplayName" "${PRODUCT}"
  WriteRegStr SHCTX "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr SHCTX "${KEY}" "Publisher" "YumeYucca"
  WriteRegStr SHCTX "${KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr SHCTX "${KEY}" "DisplayIcon" "$INSTDIR\${PRODUCT}.exe"
  WriteRegStr SHCTX "${KEY}" "UninstallString" '"$INSTDIR\uninstall.exe" /$MultiUser.InstallMode'
  WriteRegStr SHCTX "${KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /$MultiUser.InstallMode /S'
  WriteRegStr SHCTX "${KEY}" "URLInfoAbout" "https://github.com/YumeYucca/YumeBox"
  WriteRegStr SHCTX "${KEY}" "$MultiUser.InstallMode" 1
  WriteRegDWORD SHCTX "${KEY}" "EstimatedSize" ${SIZE_KB}
  WriteRegDWORD SHCTX "${KEY}" "NoModify" 1
  WriteRegDWORD SHCTX "${KEY}" "NoRepair" 1
  ${If} ${Errors}
    Abort "$(Failed)"
  ${EndIf}
  ${If} $AddToPath == 1
    !insertmacro Integrate AddPath
  ${Else}
    ReadRegDWORD $0 SHCTX "${KEY}" "PathOwned"
    ${If} $0 == 1
      !insertmacro Integrate RemovePath
    ${EndIf}
  ${EndIf}
  WriteRegStr SHCTX "${KEY}" "CliInPath" $AddToPath
  ${If} $NoShortcut != 1
  ${AndIf} $Updating != 1
    CreateShortCut "$SMPROGRAMS\${PRODUCT}.lnk" "$INSTDIR\${PRODUCT}.exe"
  ${EndIf}
  ${If} $Passive == 1
  ${OrIf} ${Silent}
    Call DesktopShortcut
    SetAutoClose true
  ${EndIf}
SectionEnd

Section Uninstall
  Call un.CloseRunningApps
  !insertmacro RemoveInstallation
  ${If} $Passive == 1
  ${OrIf} $Updating == 1
    SetAutoClose true
  ${EndIf}
SectionEnd
