; Use native PowerShell even though the NSIS host is x86. Pass paths as data, not code.
!macro Integrate action
  InitPluginsDir
  File "/oname=$PLUGINSDIR\integration.ps1" "integration.ps1"
  System::Call 'kernel32::SetEnvironmentVariableW(w "YUMEBOX_INSTALL_DIR", w "$INSTDIR")'
  ${Do}
    nsExec::ExecToStack '"$WINDIR\Sysnative\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -ExecutionPolicy RemoteSigned -File "$PLUGINSDIR\integration.ps1" ${action} $MultiUser.InstallMode ${IDENTIFIER}'
    Pop $0
    Pop $1
    ; Only notify other windows if PATH actually changed.
    ${If} $0 == "10"
      SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=2000
      ${ExitDo}
    ${EndIf}
    ${IfThen} $0 == "0" ${|} ${ExitDo} ${|}
    DetailPrint "${action} ($0): $1"
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(Failed)$\r$\n${action} ($0)$\r$\n$1" /SD IDCANCEL IDRETRY +2
    Abort "$(Failed)"
  ${Loop}
!macroend

; MultiUser calls this after selecting a scope, including when navigating back.
Function ReadInstallState
  StrCpy $Choice ""
  StrCpy $MaintenanceMode ""
  ReadRegStr $PreviousDir SHCTX "${KEY}" "InstallLocation"
  ReadRegStr $PreviousVersion SHCTX "${KEY}" "DisplayVersion"
  ReadRegStr $InnoDir HKLM "${KEY}_is1" "InstallLocation"
  ${If} $PreviousDir != ""
    StrCpy $INSTDIR $PreviousDir
  ${ElseIf} $InnoDir != ""
  ${AndIf} $MultiUser.InstallMode == "AllUsers"
    GetFullPathName $InnoDir "$InnoDir\."
    StrCpy $INSTDIR $InnoDir
  ${EndIf}
  ReadRegStr $AddToPath SHCTX "${KEY}" "CliInPath"
  ${If} $AddToPath == ""
    StrCpy $AddToPath 1
    ${If} ${Silent}
    ${OrIf} $Passive == 1
    ${OrIf} $Updating == 1
      StrCpy $AddToPath 0
    ${EndIf}
  ${EndIf}
  ClearErrors
  ${GetOptions} $CMDLINE "/ADD_TO_PATH" $0
  ${IfNot} ${Errors}
    StrCpy $AddToPath 1
  ${EndIf}
  ClearErrors
  ${GetOptions} $CMDLINE "/NO_ADD_TO_PATH" $0
  ${IfNot} ${Errors}
    StrCpy $AddToPath 0
  ${EndIf}
FunctionEnd

Function CheckScope
  ${If} $MultiUser.InstallMode == "AllUsers"
    ReadRegStr $0 HKCU "${KEY}" "InstallLocation"
  ${Else}
    ReadRegStr $0 HKLM "${KEY}" "InstallLocation"
    ${IfThen} $InnoDir != "" ${|} StrCpy $0 $InnoDir ${|}
  ${EndIf}
  ${If} $0 != ""
    MessageBox MB_OK|MB_ICONEXCLAMATION "$(Conflict)" /SD IDOK
    Abort "$(Conflict)"
  ${EndIf}
FunctionEnd

Function ValidateDirectory
  ${If} $InnoDir != ""
  ${AndIf} $MaintenanceMode == ""
    MessageBox MB_OK|MB_ICONEXCLAMATION "$(Migrate)" /SD IDOK
    Abort "$(Migrate)"
  ${EndIf}
  ${If} $PreviousDir != ""
  ${AndIf} $MaintenanceMode != "replace"
  ${AndIf} $MaintenanceMode != "remove"
  ${AndIf} $INSTDIR != $PreviousDir
    MessageBox MB_OK|MB_ICONEXCLAMATION "$(KeepDir)" /SD IDOK
    Abort "$(KeepDir)"
  ${EndIf}
FunctionEnd

Function MaintenancePage
  Call SkipPassive
  ${IfThen} $Updating == 1 ${|} Abort ${|}
  ${If} $InnoDir != ""
  ${AndIf} $MultiUser.InstallMode == "AllUsers"
    StrCpy $Compare "inno"
    StrCpy $1 "$(Migrate)"
    StrCpy $2 "$(Replace)"
    StrCpy $3 "$(RemoveOnly)"
  ${ElseIf} $PreviousDir != ""
    StrCpy $Compare 0
    ${If} $PreviousVersion != "${VERSION}"
      nsis_tauri_utils::SemverCompare "${VERSION}" "$PreviousVersion"
      Pop $Compare
    ${EndIf}
    StrCpy $1 "${PRODUCT} $PreviousVersion  →  ${VERSION}"
    ${If} $Compare == 0
      StrCpy $2 "$(Repair)"
      StrCpy $3 "$(RemoveOnly)"
    ${Else}
      ${If} $Compare == 1
        StrCpy $1 "$(Upgrade) $1"
      ${Else}
        StrCpy $1 "$(Downgrade) $1"
      ${EndIf}
      StrCpy $2 "$(Replace)"
      StrCpy $3 "$(InPlace)"
    ${EndIf}
  ${Else}
    Abort
  ${EndIf}
  !insertmacro MUI_HEADER_TEXT "$(Maintenance)" "$(Choose)"
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 36u "$1"
  Pop $0
  ${NSD_CreateRadioButton} 12u 44u -12u 20u "$2"
  Pop $Radio
  ${NSD_CreateRadioButton} 12u 70u -12u 20u "$3"
  Pop $0
  ${If} $Choice == ""
    ${If} $Compare == 1
      StrCpy $Choice 0
    ${Else}
      StrCpy $Choice 1
    ${EndIf}
  ${EndIf}
  ${If} $Choice == 1
    ${NSD_Check} $Radio
  ${Else}
    ${NSD_Check} $0
  ${EndIf}
  nsDialogs::Show
FunctionEnd

; Page callbacks only collect choices. Do not touch files or stop anything
; until the user has committed on the last page and the progress UI is visible.
Function MaintenanceLeave
  ${NSD_GetState} $Radio $Choice
  StrCpy $MaintenanceMode ""
  StrCpy $DeleteData 0
  ${If} $Compare == "inno"
    StrCpy $MaintenanceMode "replace"
    ${IfThen} $Choice == 0 ${|} StrCpy $MaintenanceMode "remove" ${|}
  ${ElseIf} $Compare == 0
    StrCpy $INSTDIR $PreviousDir
    ${IfThen} $Choice == 0 ${|} StrCpy $MaintenanceMode "remove" ${|}
  ${ElseIf} $Choice == 1
    StrCpy $MaintenanceMode "replace"
  ${Else}
    StrCpy $INSTDIR $PreviousDir
  ${EndIf}
FunctionEnd

Function SkipInstallPage
  Call SkipPassive
  ${IfThen} $MaintenanceMode == "remove" ${|} Abort ${|}
FunctionEnd

Function ProgressHeader
  ${If} $MaintenanceMode == "remove"
    !insertmacro MUI_HEADER_TEXT "$(MUI_UNTEXT_UNINSTALLING_TITLE)" "$(MUI_UNTEXT_UNINSTALLING_SUBTITLE)"
    StrCpy $ResultTitle "$(MUI_UNTEXT_FINISH_TITLE)"
    StrCpy $ResultSubtitle "$(MUI_UNTEXT_FINISH_SUBTITLE)"
  ${Else}
    StrCpy $ResultTitle "$(MUI_TEXT_FINISH_TITLE)"
    StrCpy $ResultSubtitle "$(MUI_TEXT_FINISH_SUBTITLE)"
  ${EndIf}
FunctionEnd

; The legacy installer owns its own manifest. Only run the validated machine
; uninstaller, never an arbitrary command from the current user's registry.
Function RemoveInno
  ReadRegStr $0 HKLM "${KEY}_is1" "UninstallString"
  ${If} $0 != '"$INSTDIR\unins000.exe"'
    Abort "$(Failed) $INSTDIR\unins000.exe"
  ${EndIf}
  ClearErrors
  ExecWait '"$INSTDIR\unins000.exe" /NORESTART' $1
  ${If} ${Errors}
  ${OrIf} $1 != 0
    Abort "$(Failed) unins000.exe ($1)"
  ${EndIf}
  ReadRegStr $0 HKLM "${KEY}_is1" "InstallLocation"
  ${IfThen} $0 != "" ${|} Abort "$(Failed) unins000.exe" ${|}
FunctionEnd
