; The NSIS host is x86 for both target architectures. QueryFullProcessImageNameW
; resolves native 64-bit images too. Never terminate a process by basename alone.
!macro ProcessGuard prefix
Function ${prefix}CloseRunningApps
  ${IfNot} ${FileExists} "$INSTDIR\${PRODUCT}.exe"
  ${AndIfNot} ${FileExists} "$INSTDIR\mihomo-alpha.exe"
    Return
  ${EndIf}

  ; PROCESSENTRY32W: &l4 fills dwSize. Keep the same process handle across
  ; the confirmation dialog so a recycled PID can never refer to a new process.
  System::Call 'kernel32::CreateToolhelp32Snapshot(i 2, i 0)p.r0'
  ${IfThen} $0 = -1 ${|} Abort "$(Failed) CreateToolhelp32Snapshot" ${|}
  System::Call /NOUNLOAD '*(&l4, i, i, p, i, i, i, i, i, &w260)p.r1'
  StrCpy $8 0
  StrCpy $9 ""
  System::Call /NOUNLOAD 'kernel32::Process32FirstW(p r0, p r1)i.r2'
  ${IfThen} $2 == 0 ${|} StrCpy $9 "Process32FirstW" ${|}
  ${While} $2 != 0
    System::Call /NOUNLOAD '*$1(i, i, i .r3, p, i, i, i, i, i, &w260 .r4)'
    ${If} $4 == "${PRODUCT}.exe"
    ${OrIf} $4 == "mihomo-alpha.exe"
      ; PROCESS_QUERY_LIMITED_INFORMATION | SYNCHRONIZE | PROCESS_TERMINATE
      System::Call 'kernel32::OpenProcess(i 0x101001, i 0, i r3)p.r5'
      ${If} $5 != 0
        System::Call 'kernel32::QueryFullProcessImageNameW(p r5, i 0, w .r7, *i ${NSIS_MAX_STRLEN})i.r6'
        ${If} $6 != 0
        ${AndIf} $7 == "$INSTDIR\$4"
          ${If} $8 == 0
            ${If} $Passive != 1
              MessageBox MB_OKCANCEL|MB_ICONEXCLAMATION "$(CloseApp)" /SD IDCANCEL IDCANCEL +2
              StrCpy $8 1
            ${EndIf}
          ${EndIf}
          ${If} $8 == 1
            System::Call 'kernel32::TerminateProcess(p r5, i 1)i.r6'
            ; The process may have exited on its own during confirmation.
            System::Call 'kernel32::WaitForSingleObject(p r5, i 5000)i.r6'
            ${IfThen} $6 != 0 ${|} StrCpy $9 "$7 (PID $3)" ${|}
          ${Else}
            StrCpy $9 "cancel"
          ${EndIf}
        ${EndIf}
        System::Call 'kernel32::CloseHandle(p r5)'
        ${IfThen} $9 != "" ${|} ${ExitWhile} ${|}
      ${EndIf}
    ${EndIf}
    System::Call /NOUNLOAD 'kernel32::Process32NextW(p r0, p r1)i.r2'
  ${EndWhile}
  System::Free $1
  System::Call 'kernel32::CloseHandle(p r0)'
  ${If} $9 == "cancel"
    Abort
  ${ElseIf} $9 != ""
    MessageBox MB_OK|MB_ICONSTOP "$(Failed)$\r$\n$9" /SD IDOK
    Abort "$(Failed) $9"
  ${EndIf}
FunctionEnd
!macroend

!insertmacro ProcessGuard ""
!insertmacro ProcessGuard "un."
