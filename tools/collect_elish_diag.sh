#!/bin/sh
# ==============================================================================
# Elish (Xiaomi Pad 5 Pro) HyperOS 4 (D09) Read-Only Diagnostic Collector
# ==============================================================================
# - Strictly POSIX sh (Android /system/bin/sh mksh, toybox/busybox ash, dash, Git Bash)
# - 100% READ-ONLY against device/system state (writes ONLY one report file in OUT_DIR)
# - Automatic PII redaction applied to EVERY output line before hitting disk
#
# Usage:
#   sh collect_elish_diag.sh [OUT_DIR]
#   su -c "sh /sdcard/Download/collect_elish_diag.sh"
#   sh collect_elish_diag.sh --redact-stdin
#   sh collect_elish_diag.sh -h | --help
# ==============================================================================

DIAG_VERSION="1.0.0"
DIAG_DEFAULT_OUT_DIR="/sdcard/Download"
DIAG_MODE="collect"
DIAG_OUT_DIR="$DIAG_DEFAULT_OUT_DIR"
DIAG_ENV_MODE="non-android-host"
DIAG_LIVE_SERIAL_1=""
DIAG_LIVE_SERIAL_2=""
DIAG_LIVE_SERIAL_3=""
DIAG_LIVE_SERIAL_1_ESC=""
DIAG_LIVE_SERIAL_2_ESC=""
DIAG_LIVE_SERIAL_3_ESC=""

print_help() {
  cat << 'EOF'
Elish HyperOS 4 (D09) Read-Only Diagnostic Collector (v1.0.0)

Usage:
  sh collect_elish_diag.sh [OUT_DIR]
      Collect a read-only, PII-redacted diagnostic snapshot into OUT_DIR
      (default: /sdcard/Download/elish_diag_YYYYMMDD_HHMMSS.txt).

  su -c "sh /sdcard/Download/collect_elish_diag.sh"
      Recommended on-device invocation with KernelSU root so kernel logs
      (dmesg), /proc/modules, wakeup sources, and /data/adb/modules metadata
      can be read cleanly.

  sh collect_elish_diag.sh --redact-stdin
      Read stdin, apply the exact production PII redaction pipeline, and
      write the redacted result to stdout without creating any files.

  sh collect_elish_diag.sh -h | --help
      Show this help message and exit.

Safety guarantees:
  - Zero system writes, zero property changes, zero AppOps/service changes.
  - Skips reading USB sysfs serial files and never dumps raw ro.serialno.
  - Redacts serial numbers, MAC addresses, IMEI/MEID/ICCID/IMSI, personal
    user paths/names, emails, and labeled Wi-Fi SSID/IP fields before writing.
EOF
}

# ------------------------------------------------------------------------------
# Argument parsing
# ------------------------------------------------------------------------------
if [ "$#" -gt 1 ]; then
  printf '%s\n' "ERROR: Too many arguments. Run with --help for usage." >&2
  exit 2
fi

if [ "$#" -eq 1 ]; then
  case "$1" in
    -h|--help)
      print_help
      exit 0
      ;;
    --redact-stdin)
      DIAG_MODE="redact-stdin"
      ;;
    -*)
      printf '%s\n' "ERROR: Unknown option '$1'. Run with --help for usage." >&2
      exit 2
      ;;
    *)
      DIAG_OUT_DIR="$1"
      ;;
  esac
fi

# ------------------------------------------------------------------------------
# PII redaction pipeline (100% POSIX BRE sed, zero bashisms, zero temp files)
# ------------------------------------------------------------------------------
prepare_serial_pattern() {
  _ps_raw="$1"
  case "$_ps_raw" in
    ""|"unknown"|"UNKNOWN"|"Unknown"|"default"|"DEFAULT"|"none"|"NONE"|"null"|"NULL")
      return 0
      ;;
  esac
  if [ "${#_ps_raw}" -lt 6 ]; then
    return 0
  fi
  printf '%s' "$_ps_raw" | sed 's|[]\.*[^$/]|\\&|g'
}

init_dynamic_redaction() {
  DIAG_LIVE_SERIAL_1=""
  DIAG_LIVE_SERIAL_2=""
  DIAG_LIVE_SERIAL_3=""
  if command -v getprop >/dev/null 2>&1; then
    DIAG_LIVE_SERIAL_1="$(getprop ro.serialno </dev/null 2>/dev/null | tr -d '\r\n')"
    DIAG_LIVE_SERIAL_2="$(getprop ro.boot.serialno </dev/null 2>/dev/null | tr -d '\r\n')"
    DIAG_LIVE_SERIAL_3="$(getprop ro.ril.oem.sno </dev/null 2>/dev/null | tr -d '\r\n')"
  fi

  DIAG_LIVE_SERIAL_1_ESC="$(prepare_serial_pattern "$DIAG_LIVE_SERIAL_1")"
  DIAG_LIVE_SERIAL_2_ESC="$(prepare_serial_pattern "$DIAG_LIVE_SERIAL_2")"
  DIAG_LIVE_SERIAL_3_ESC="$(prepare_serial_pattern "$DIAG_LIVE_SERIAL_3")"

  if [ "$DIAG_LIVE_SERIAL_2_ESC" = "$DIAG_LIVE_SERIAL_1_ESC" ]; then
    DIAG_LIVE_SERIAL_2_ESC=""
  fi
  if [ "$DIAG_LIVE_SERIAL_3_ESC" = "$DIAG_LIVE_SERIAL_1_ESC" ] || [ "$DIAG_LIVE_SERIAL_3_ESC" = "$DIAG_LIVE_SERIAL_2_ESC" ]; then
    DIAG_LIVE_SERIAL_3_ESC=""
  fi
}

redact_live_serials() {
  if [ -n "$DIAG_LIVE_SERIAL_1_ESC" ] && [ -n "$DIAG_LIVE_SERIAL_2_ESC" ] && [ -n "$DIAG_LIVE_SERIAL_3_ESC" ]; then
    sed \
      -e "s/${DIAG_LIVE_SERIAL_1_ESC}/[REDACTED_SERIAL]/g" \
      -e "s/${DIAG_LIVE_SERIAL_2_ESC}/[REDACTED_SERIAL]/g" \
      -e "s/${DIAG_LIVE_SERIAL_3_ESC}/[REDACTED_SERIAL]/g"
  elif [ -n "$DIAG_LIVE_SERIAL_1_ESC" ] && [ -n "$DIAG_LIVE_SERIAL_2_ESC" ]; then
    sed \
      -e "s/${DIAG_LIVE_SERIAL_1_ESC}/[REDACTED_SERIAL]/g" \
      -e "s/${DIAG_LIVE_SERIAL_2_ESC}/[REDACTED_SERIAL]/g"
  elif [ -n "$DIAG_LIVE_SERIAL_1_ESC" ] && [ -n "$DIAG_LIVE_SERIAL_3_ESC" ]; then
    sed \
      -e "s/${DIAG_LIVE_SERIAL_1_ESC}/[REDACTED_SERIAL]/g" \
      -e "s/${DIAG_LIVE_SERIAL_3_ESC}/[REDACTED_SERIAL]/g"
  elif [ -n "$DIAG_LIVE_SERIAL_2_ESC" ] && [ -n "$DIAG_LIVE_SERIAL_3_ESC" ]; then
    sed \
      -e "s/${DIAG_LIVE_SERIAL_2_ESC}/[REDACTED_SERIAL]/g" \
      -e "s/${DIAG_LIVE_SERIAL_3_ESC}/[REDACTED_SERIAL]/g"
  elif [ -n "$DIAG_LIVE_SERIAL_1_ESC" ]; then
    sed -e "s/${DIAG_LIVE_SERIAL_1_ESC}/[REDACTED_SERIAL]/g"
  elif [ -n "$DIAG_LIVE_SERIAL_2_ESC" ]; then
    sed -e "s/${DIAG_LIVE_SERIAL_2_ESC}/[REDACTED_SERIAL]/g"
  elif [ -n "$DIAG_LIVE_SERIAL_3_ESC" ]; then
    sed -e "s/${DIAG_LIVE_SERIAL_3_ESC}/[REDACTED_SERIAL]/g"
  else
    cat
  fi
}

redact_static() {
  sed \
    -e 's/^/ /' \
    -e 's/$/ /' \
    -e 's/\(\[[Rr][Oo]\.[Ss][Ee][Rr][Ii][Aa][Ll][Nn][Oo]\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_SERIAL]/g' \
    -e 's/\(\[[Rr][Oo]\.[Bb][Oo][Oo][Tt]\.[Ss][Ee][Rr][Ii][Aa][Ll][Nn][Oo]\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_SERIAL]/g' \
    -e 's/\(\[[Rr][Oo]\.[Rr][Ii][Ll]\.[Oo][Ee][Mm]\.[Ss][Nn][Oo]\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_SERIAL]/g' \
    -e 's/\([Aa][Nn][Dd][Rr][Oo][Ii][Dd][Bb][Oo][Oo][Tt]\.[Ss][Ee][Rr][Ii][Aa][Ll][Nn][Oo][[:space:]]*=[[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_SERIAL]/g' \
    -e 's/\([Rr][Oo]\.[Bb][Oo][Oo][Tt]\.[Ss][Ee][Rr][Ii][Aa][Ll][Nn][Oo][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_SERIAL]/g' \
    -e 's/\([Rr][Oo]\.[Ss][Ee][Rr][Ii][Aa][Ll][Nn][Oo][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_SERIAL]/g' \
    -e 's/\([Rr][Oo]\.[Rr][Ii][Ll]\.[Oo][Ee][Mm]\.[Ss][Nn][Oo][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_SERIAL]/g' \
    -e 's/\([Ss][Ee][Rr][Ii][Aa][Ll][Nn][Uu][Mm][Bb][Ee][Rr][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_SERIAL]/g' \
    -e 's/\([Ii][Ss][Ee][Rr][Ii][Aa][Ll][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_SERIAL]/g' \
    -e 's/\([^A-Za-z0-9_][Ss][Ee][Rr][Ii][Aa][Ll][Nn][Oo][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_SERIAL]/g' \
    -e 's/\([^A-Za-z0-9_][Ss][Ee][Rr][Ii][Aa][Ll][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_SERIAL]/g' \
    -e 's/\(Uniq=\)[^[:space:]][^[:space:]]*/\1[REDACTED_UNIQ]/g' \
    -e 's/\(\[[^]]*[Ii][Mm][Ee][Ii][^]]*\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_IMEI]/g' \
    -e 's/\(\[[^]]*[Mm][Ee][Ii][Dd][^]]*\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_MEID]/g' \
    -e 's/\(\[[^]]*[Ii][Cc][Cc][Ii][Dd][^]]*\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_ICCID]/g' \
    -e 's/\(\[[^]]*[Ii][Mm][Ss][Ii][^]]*\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_IMSI]/g' \
    -e 's/\([Ii][Mm][Ee][Ii][0-9]*[[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_IMEI]/g' \
    -e 's/\([Mm][Ee][Ii][Dd][0-9]*[[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_MEID]/g' \
    -e 's/\([Ii][Cc][Cc][Ii][Dd][0-9]*[[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_ICCID]/g' \
    -e 's/\([Ii][Mm][Ss][Ii][0-9]*[[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_IMSI]/g' \
    -e 's/\(\[[^]]*[Bb][Ss][Ss][Ii][Dd][^]]*\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_MAC]/g' \
    -e 's/\(\[[^]]*[Mm][Aa][Cc][Aa][Dd][Dd][Rr][^]]*\][[:space:]]*:[[:space:]]*\)\[[^]]*\]/\1[REDACTED_MAC]/g' \
    -e 's/\([Bb][Ss][Ss][Ii][Dd][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_MAC]/g' \
    -e 's/\([Mm][Aa][Cc][Aa][Dd][Dd][Rr][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_MAC]/g' \
    -e 's/\([Mm][Aa][Cc]_[Aa][Dd][Dd][Rr][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_MAC]/g' \
    -e 's/\([^A-Za-z0-9_][Mm][Aa][Cc][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_MAC]/g' \
    -e 's/\([^0-9A-Fa-f:]\)[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]\([^0-9A-Fa-f:]\)/\1[REDACTED_MAC]\2/g' \
    -e 's/\([^0-9A-Fa-f:]\)[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]:[0-9A-Fa-f][0-9A-Fa-f]\([^0-9A-Fa-f:]\)/\1[REDACTED_MAC]\2/g' \
    -e 's/\([^0-9A-Fa-f-]\)[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]\([^0-9A-Fa-f-]\)/\1[REDACTED_MAC]\2/g' \
    -e 's/\([^0-9A-Fa-f-]\)[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]-[0-9A-Fa-f][0-9A-Fa-f]\([^0-9A-Fa-f-]\)/\1[REDACTED_MAC]\2/g' \
    -e 's/\([^0-9A-Za-z]\)[0-9]\{19,20\}\([^0-9A-Za-z]\)/\1[REDACTED_ICCID]\2/g' \
    -e 's/\([^0-9A-Za-z]\)[0-9]\{19,20\}\([^0-9A-Za-z]\)/\1[REDACTED_ICCID]\2/g' \
    -e 's/\([^0-9A-Za-z]\)[0-9]\{15\}\([^0-9A-Za-z]\)/\1[REDACTED_IMEI]\2/g' \
    -e 's/\([^0-9A-Za-z]\)[0-9]\{15\}\([^0-9A-Za-z]\)/\1[REDACTED_IMEI]\2/g' \
    -e 's|\([A-Za-z]:[\/][Uu][Ss][Ee][Rr][Ss]\\\)[^\/:;,"'\''<>|=][^\/:;,"'\''<>|=]*\\|\1[REDACTED_USER]\\|g' \
    -e 's|\([A-Za-z]:/[Uu][Ss][Ee][Rr][Ss]/\)[^\/:;,"'\''<>|=][^\/:;,"'\''<>|=]*/|\1[REDACTED_USER]/|g' \
    -e 's|\([A-Za-z]:[\/][Uu][Ss][Ee][Rr][Ss][\/]\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]*\(["'\'',;|)>]\)|\1[REDACTED_USER]\2|g' \
    -e 's|\([A-Za-z]:[\/][Uu][Ss][Ee][Rr][Ss][\/]\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]* $|\1[REDACTED_USER] |g' \
    -e 's|\([A-Za-z]:[\/][Uu][Ss][Ee][Rr][Ss][\/]\)[^[:space:]\/,;"]\([^[:space:]\/,;"]*\)|\1[REDACTED_USER]|g' \
    -e 's|\([^A-Za-z0-9_]/[A-Za-z]/[Uu][Ss][Ee][Rr][Ss]/\)[^\/:;,"'\''<>|=][^\/:;,"'\''<>|=]*/|\1[REDACTED_USER]/|g' \
    -e 's|\([^A-Za-z0-9_]/[A-Za-z]/[Uu][Ss][Ee][Rr][Ss]/\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]*\(["'\'',;|)>]\)|\1[REDACTED_USER]\2|g' \
    -e 's|\([^A-Za-z0-9_]/[A-Za-z]/[Uu][Ss][Ee][Rr][Ss]/\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]* $|\1[REDACTED_USER] |g' \
    -e 's|\([^A-Za-z0-9_]/[A-Za-z]/[Uu][Ss][Ee][Rr][Ss]/\)[^[:space:]\/,;"]\([^[:space:]\/,;"]*\)|\1[REDACTED_USER]|g' \
    -e 's|\([^A-Za-z0-9_]/[Uu][Ss][Ee][Rr][Ss]/\)[^\/:;,"'\''<>|=][^\/:;,"'\''<>|=]*/|\1[REDACTED_USER]/|g' \
    -e 's|\([^A-Za-z0-9_]/[Uu][Ss][Ee][Rr][Ss]/\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]*\(["'\'',;|)>]\)|\1[REDACTED_USER]\2|g' \
    -e 's|\([^A-Za-z0-9_]/[Uu][Ss][Ee][Rr][Ss]/\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]* $|\1[REDACTED_USER] |g' \
    -e 's|\([^A-Za-z0-9_]/[Uu][Ss][Ee][Rr][Ss]/\)[^[:space:]\/,;"]\([^[:space:]\/,;"]*\)|\1[REDACTED_USER]|g' \
    -e 's|\(\\[Uu][Ss][Ee][Rr][Ss]\\\)[^\/:;,"'\''<>|=][^\/:;,"'\''<>|=]*\([\/]\)|\1[REDACTED_USER]\2|g' \
    -e 's|\(\\[Uu][Ss][Ee][Rr][Ss]\\\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]*\(["'\'',;|)>]\)|\1[REDACTED_USER]\2|g' \
    -e 's|\(\\[Uu][Ss][Ee][Rr][Ss]\\\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]* $|\1[REDACTED_USER] |g' \
    -e 's|\(\\[Uu][Ss][Ee][Rr][Ss]\\\)[^[:space:]\/,;"]\([^[:space:]\/,;"]*\)|\1[REDACTED_USER]|g' \
    -e 's|\([^A-Za-z0-9_]/[Hh][Oo][Mm][Ee]/\)[^\/:;,"'\''<>|=][^\/:;,"'\''<>|=]*/|\1[REDACTED_USER]/|g' \
    -e 's|\([^A-Za-z0-9_]/[Hh][Oo][Mm][Ee]/\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]*\(["'\'',;|)>]\)|\1[REDACTED_USER]\2|g' \
    -e 's|\([^A-Za-z0-9_]/[Hh][Oo][Mm][Ee]/\)[^\/:;,"'\''<>|=)][^\/:;,"'\''<>|=)]* $|\1[REDACTED_USER] |g' \
    -e 's|\([^A-Za-z0-9_]/[Hh][Oo][Mm][Ee]/\)[^[:space:]\/,;"]\([^[:space:]\/,;"]*\)|\1[REDACTED_USER]|g' \
    -e 's/\([^A-Za-z0-9_]USER=\)[^=,;"<>|][^=,;"<>|]* $/\1[REDACTED_USER] /g' \
    -e 's/\([^A-Za-z0-9_]USERNAME=\)[^=,;"<>|][^=,;"<>|]* $/\1[REDACTED_USER] /g' \
    -e 's/\([^A-Za-z0-9_]LOGNAME=\)[^=,;"<>|][^=,;"<>|]* $/\1[REDACTED_USER] /g' \
    -e 's/\([^A-Za-z0-9_]USER=\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_USER]/g' \
    -e 's/\([^A-Za-z0-9_]USERNAME=\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_USER]/g' \
    -e 's/\([^A-Za-z0-9_]LOGNAME=\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_USER]/g' \
    -e 's/\([^A-Za-z0-9._%+-]\)[A-Za-z0-9._%+-][A-Za-z0-9._%+-]*@[A-Za-z0-9.-][A-Za-z0-9.-]*\.[A-Za-z][A-Za-z][A-Za-z]*\([^A-Za-z0-9.-]\)/\1[REDACTED_EMAIL]\2/g' \
    -e 's/\([^A-Za-z0-9._%+-]\)[A-Za-z0-9._%+-][A-Za-z0-9._%+-]*@[A-Za-z0-9.-][A-Za-z0-9.-]*\.[A-Za-z][A-Za-z][A-Za-z]*\([^A-Za-z0-9.-]\)/\1[REDACTED_EMAIL]\2/g' \
    -e 's/\([^A-Za-z0-9_][Ss][Ss][Ii][Dd][[:space:]]*[=:][[:space:]]*\)"[^"]*"/\1"[REDACTED_SSID]"/g' \
    -e 's/\([^A-Za-z0-9_][Ss][Ss][Ii][Dd][[:space:]]*[=:][[:space:]]*\)[^[:space:]",;][^[:space:]",;]*/\1[REDACTED_SSID]/g' \
    -e 's/\([^A-Za-z0-9_]inet[[:space:]][[:space:]]*\)[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*[^[:space:],;]*/\1[REDACTED_IP]/g' \
    -e 's/\([^A-Za-z0-9_]inet[[:space:]][[:space:]]*addr:\)[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*[^[:space:],;]*/\1[REDACTED_IP]/g' \
    -e 's/\([^A-Za-z0-9_]inet6[[:space:]][[:space:]]*\)[0-9A-Fa-f:][0-9A-Fa-f:]*[^[:space:],;]*/\1[REDACTED_IP6]/g' \
    -e 's/\([Ii][Pp]_[Aa][Dd][Dd][Rr][Ee][Ss][Ss][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_IP]/g' \
    -e 's/\([Ii][Pp][Aa][Dd][Dd][Rr][Ee][Ss][Ss][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_IP]/g' \
    -e 's/\([Ii][Pp]_[Aa][Dd][Dd][Rr][[:space:]]*[=:][[:space:]]*\)[^[:space:],;"][^[:space:],;"]*/\1[REDACTED_IP]/g' \
    -e 's/^ //' \
    -e 's/ $//'
}

redact_stream() {
  redact_live_serials | redact_static
}

if [ "$DIAG_MODE" = "redact-stdin" ]; then
  init_dynamic_redaction
  redact_stream
  exit $?
fi

# ------------------------------------------------------------------------------
# Output directory validation (reject system paths, traversal, and symlinks)
# ------------------------------------------------------------------------------
is_protected_path() {
  _pp="$(printf '%s' "$1" | tr '\\' '/' | sed 's|//*|/|g')"
  while [ "$_pp" != "/" ]; do
    case "$_pp" in
      */)
        _pp="${_pp%/}"
        ;;
      *)
        break
        ;;
    esac
  done
  case "$_pp" in
    /|/sys|/sys/*|/proc|/proc/*|/dev|/dev/*|/system|/system/*|/system_ext|/system_ext/*|/product|/product/*|/vendor|/vendor/*|/odm|/odm/*|/mi_ext|/mi_ext/*|/data/adb|/data/adb/*|/etc|/etc/*|/bin|/bin/*|/sbin|/sbin/*|/apex|/apex/*|/boot|/boot/*|/root|/root/*)
      return 0
      ;;
  esac
  return 1
}

validate_and_prepare_out_dir() {
  _dir="$1"
  if [ -z "$_dir" ]; then
    printf '%s\n' "ERROR: Output directory must not be empty." >&2
    return 1
  fi

  case "$_dir" in
    -*)
      printf '%s\n' "ERROR: Output directory must not start with '-'." >&2
      return 1
      ;;
    ..|../*|*/..|*/../*|*\\..|..\\*|*\\..\\*|.|./*|*/.|*/./*|*\\.|.\\*|*\\.\\*)
      printf '%s\n' "ERROR: Relative dot segments ('.' or '..') are not allowed in output directory." >&2
      return 1
      ;;
  esac

  _nl_check="$(printf '%s' "$_dir" | tr -d '\r\n')"
  if [ "$_nl_check" != "$_dir" ]; then
    printf '%s\n' "ERROR: Output directory must not contain newline characters." >&2
    return 1
  fi

  # Trim trailing slashes unless root or Windows drive root
  while [ "$_dir" != "/" ]; do
    case "$_dir" in
      [A-Za-z]:/|[A-Za-z]:\\)
        break
        ;;
      */)
        _dir="${_dir%/}"
        ;;
      *\\)
        _dir="${_dir%\\}"
        ;;
      *)
        break
        ;;
    esac
  done

  if is_protected_path "$_dir"; then
    printf '%s\n' "ERROR: Refusing to write into protected system path: $_dir" >&2
    return 1
  fi

  if [ -L "$_dir" ]; then
    printf '%s\n' "ERROR: Refusing to write into symlink output directory: $_dir" >&2
    return 1
  fi

  if [ -e "$_dir" ] && [ ! -d "$_dir" ]; then
    printf '%s\n' "ERROR: Output target exists and is not a directory: $_dir" >&2
    return 1
  fi

  if [ ! -d "$_dir" ]; then
    if ! mkdir -p "$_dir" 2>/dev/null; then
      printf '%s\n' "ERROR: Failed to create output directory: $_dir" >&2
      return 1
    fi
  fi

  if [ -L "$_dir" ] || [ ! -d "$_dir" ]; then
    printf '%s\n' "ERROR: Output directory validation failed after mkdir: $_dir" >&2
    return 1
  fi

  _phys_dir="$(cd "$_dir" 2>/dev/null && pwd -P 2>/dev/null)"
  if [ -n "$_phys_dir" ] && is_protected_path "$_phys_dir"; then
    printf '%s\n' "ERROR: Resolved output directory points to protected system path: $_dir" >&2
    return 1
  fi

  DIAG_OUT_DIR="$_dir"
  return 0
}

# ------------------------------------------------------------------------------
# Read-only probe helpers (every probe fails soft to [unavailable])
# ------------------------------------------------------------------------------
section_hdr() {
  printf '\n==============================================================================\n'
  printf '[%s]\n' "$1"
  printf '==============================================================================\n'
}

sub_hdr() {
  printf '\n--- %s ---\n' "$1"
}

read_prop_safe() {
  _rp_key="$1"
  if command -v getprop >/dev/null 2>&1; then
    _rp_val="$(getprop "$_rp_key" </dev/null 2>/dev/null | tr -d '\r')"
    if [ -n "$_rp_val" ]; then
      printf '%s=%s\n' "$_rp_key" "$_rp_val"
    else
      printf '%s=[empty]\n' "$_rp_key"
    fi
  else
    printf '%s=[unavailable]\n' "$_rp_key"
  fi
}

read_file_line() {
  _rf_label="$1"
  _rf_path="$2"
  if [ -r "$_rf_path" ] && [ ! -d "$_rf_path" ]; then
    _rf_val="$(head -n 1 "$_rf_path" 2>/dev/null | tr -d '\r')"
    if [ -n "$_rf_val" ]; then
      printf '%s=%s\n' "$_rf_label" "$_rf_val"
    else
      printf '%s=[empty]\n' "$_rf_label"
    fi
  else
    printf '%s=[unavailable]\n' "$_rf_label"
  fi
}

read_file_bounded() {
  _rb_path="$1"
  _rb_lines="$2"
  if [ -r "$_rb_path" ] && [ -f "$_rb_path" ]; then
    tail -n "$_rb_lines" "$_rb_path" 2>/dev/null || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '[unavailable]'
  fi
}

read_sha256_safe() {
  _rs_path="$1"
  if [ ! -f "$_rs_path" ] || [ ! -r "$_rs_path" ]; then
    printf '%s\n' '[unavailable]'
    return 0
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$_rs_path" 2>/dev/null || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '[unavailable: sha256sum missing]'
  fi
}

read_size_safe() {
  _sz_path="$1"
  if [ -f "$_sz_path" ] && [ -r "$_sz_path" ]; then
    _sz_bytes="$(wc -c < "$_sz_path" 2>/dev/null | tr -d ' \t\r\n')"
    if [ -n "$_sz_bytes" ]; then
      printf '%s bytes\n' "$_sz_bytes"
    else
      printf '%s\n' '[unavailable]'
    fi
  else
    printf '%s\n' '[unavailable]'
  fi
}

safe_ls_entry() {
  _le_path="$1"
  if [ -e "$_le_path" ] || [ -L "$_le_path" ]; then
    ls -ldZ "$_le_path" 2>/dev/null || ls -ld "$_le_path" 2>/dev/null || printf '%s\n' '[unavailable]'
  else
    printf '%s: [absent]\n' "$_le_path"
  fi
}

safe_ls_dir() {
  _ld_path="$1"
  if [ -d "$_ld_path" ] && [ -r "$_ld_path" ]; then
    ls -laZ "$_ld_path" 2>/dev/null || ls -la "$_ld_path" 2>/dev/null || printf '%s\n' '[unavailable]'
  else
    printf '%s: [unavailable]\n' "$_ld_path"
  fi
}

detect_environment() {
  DIAG_ENV_MODE="non-android-host"
  if command -v getprop >/dev/null 2>&1; then
    if [ -f /system/build.prop ] || [ -f /vendor/build.prop ] || [ -d /system/framework ]; then
      DIAG_ENV_MODE="android"
    fi
  fi
}

# ------------------------------------------------------------------------------
# Diagnostic collection sections (ALL stdout passes through redact_stream)
# ------------------------------------------------------------------------------
collect_section_metadata() {
  section_hdr "1. COLLECTOR METADATA & EXECUTION CONTEXT"
  printf 'collector=collect_elish_diag.sh v%s\n' "$DIAG_VERSION"
  printf 'mode=read-only, pii-redacted\n'
  printf 'timestamp=%s\n' "$(date '+%Y-%m-%d %H:%M:%S %z' 2>/dev/null || date 2>/dev/null || printf '[unavailable]')"
  printf 'environment=%s\n' "$DIAG_ENV_MODE"
  printf 'output_dir=%s\n' "$DIAG_OUT_DIR"

  _uid="$(id -u 2>/dev/null | tr -d '\r\n')"
  _gid="$(id -g 2>/dev/null | tr -d '\r\n')"
  if [ -n "$_uid" ]; then
    printf 'uid=%s\n' "$_uid"
  else
    printf 'uid=[unavailable]\n'
  fi
  if [ -n "$_gid" ]; then
    printf 'gid=%s\n' "$_gid"
  else
    printf 'gid=[unavailable]\n'
  fi

  if [ "$_uid" = "0" ]; then
    printf 'privilege=root\n'
    printf 'id=%s\n' "$(id 2>/dev/null || printf '[unavailable]')"
  elif [ "$_uid" = "2000" ]; then
    printf 'privilege=adb_shell\n'
    printf 'id=%s\n' "$(id 2>/dev/null || printf '[unavailable]')"
  else
    printf 'privilege=non_root\n'
    if command -v id >/dev/null 2>&1; then
      printf 'id=%s\n' "$(id 2>/dev/null | sed 's/([^)]*)/([REDACTED])/g')"
    else
      printf 'id=[unavailable]\n'
    fi
  fi

  if command -v uname >/dev/null 2>&1; then
    _nodename="$(uname -n 2>/dev/null | tr -d '\r\n')"
    if [ "$_nodename" = "localhost" ] || [ -z "$_nodename" ]; then
      printf 'uname=%s\n' "$(uname -a 2>/dev/null || printf '[unavailable]')"
    else
      printf 'uname=%s\n' "$(uname -a 2>/dev/null | sed 's/^\([^[:space:]][^[:space:]]*[[:space:]][[:space:]]*\)[^[:space:]][^[:space:]]*/\1[REDACTED_HOST]/')"
    fi
  else
    printf 'uname=[unavailable]\n'
  fi
}

collect_section_os_ksu() {
  section_hdr "2. OS / BUILD / BOOT / KERNELSU & MODULES"

  sub_hdr "Key ro.* & Boot Properties (allowlist; raw serials excluded)"
  for _p in \
    ro.product.device \
    ro.product.vendor.device \
    ro.product.odm.device \
    ro.product.model \
    ro.product.manufacturer \
    ro.product.name \
    ro.build.version.release \
    ro.build.version.sdk \
    ro.build.version.security_patch \
    ro.build.display.id \
    ro.build.fingerprint \
    ro.build.type \
    ro.build.tags \
    ro.build.date \
    ro.mi.os.version.incremental \
    ro.mi.os.version.name \
    ro.system.build.version.incremental \
    ro.boot.slot_suffix \
    ro.boot.verifiedbootstate \
    ro.boot.flash.locked \
    ro.boot.vbmeta.device_state \
    sys.boot_completed; do
    read_prop_safe "$_p"
  done

  if [ -n "$DIAG_LIVE_SERIAL_1" ] || [ -n "$DIAG_LIVE_SERIAL_2" ]; then
    printf 'serial_redaction_probe=active (live serial literals masked)\n'
  else
    printf 'serial_redaction_probe=static-only (no live ro.serialno detected)\n'
  fi

  sub_hdr "Boot ID, Uptime & /proc/cmdline (redacted)"
  read_file_line "boot_id" "/proc/sys/kernel/random/boot_id"
  read_file_line "proc_uptime" "/proc/uptime"
  read_file_line "proc_cmdline" "/proc/cmdline"

  sub_hdr "KernelSU & /data/adb/modules Metadata (read-only)"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v ksud >/dev/null 2>&1; then
    printf 'ksud_version=%s\n' "$(ksud -V </dev/null 2>/dev/null | head -n 1 || printf '[unavailable]')"
  else
    printf 'ksud_version=[unavailable]\n'
  fi
  safe_ls_entry "/data/adb/ksu"
  safe_ls_entry "/data/adb/modules"

  if [ -d /data/adb/modules ] && [ -r /data/adb/modules ]; then
    safe_ls_dir "/data/adb/modules"
    _mod_found="0"
    for _m in /data/adb/modules/*; do
      [ -d "$_m" ] || continue
      _mod_found="1"
      printf '\n[module] %s\n' "$_m"
      if [ -r "$_m/module.prop" ]; then
        cat "$_m/module.prop" 2>/dev/null
      else
        printf 'module.prop=[unavailable]\n'
      fi
      if [ -e "$_m/disable" ]; then printf 'flag_disable=PRESENT\n'; else printf 'flag_disable=absent\n'; fi
      if [ -e "$_m/remove" ]; then printf 'flag_remove=PRESENT\n'; else printf 'flag_remove=absent\n'; fi
      if [ -e "$_m/update" ]; then printf 'flag_update=PRESENT\n'; else printf 'flag_update=absent\n'; fi
      if [ -e "$_m/uninstall.sh" ]; then printf 'uninstall.sh=PRESENT\n'; else printf 'uninstall.sh=absent\n'; fi
      if [ -f "$_m/config.conf" ] && [ -r "$_m/config.conf" ]; then
        printf '[config.conf]\n'
        cat "$_m/config.conf" 2>/dev/null
      fi
      if [ -e "$_m/.appops_init_u0" ]; then
        printf 'marker_.appops_init_u0=PRESENT (%s)\n' "$(head -n 1 "$_m/.appops_init_u0" 2>/dev/null | tr -d '\r')"
      fi
      if [ -e "$_m/system/product/priv-app/MiSound/.replace" ]; then
        printf 'stale_replace_marker=PRESENT\n'
      fi
    done
    if [ "$_mod_found" = "0" ]; then
      printf '%s\n' '[no modules found]'
    fi
  else
    printf '%s\n' '/data/adb/modules: [unavailable or requires root]'
  fi

  sub_hdr "Module & Init Logs in /data/local/tmp (read-only, tail 100)"
  for _lf in \
    /data/local/tmp/elish_dashuoshu_init.log \
    /data/local/tmp/elish_power_opt.log \
    /data/local/tmp/elish_power_baseline.log \
    /data/local/tmp/elish_multiapp_volume_mount.log \
    /data/local/tmp/elish_multiapp_volume.log \
    /data/local/tmp/elish_pogo_usb_mount.log \
    /data/local/tmp/elish_pogo_usb.log; do
    printf '\n[log] %s\n' "$_lf"
    read_file_bounded "$_lf" 100
  done

  sub_hdr "Relevant Mount Entries (/proc/mounts, read-only)"
  if [ -r /proc/mounts ]; then
    _mnt_hits="$(grep -E 'MiSound|elish\.xml|/product|/vendor|/data/adb|overlay' /proc/mounts 2>/dev/null | head -n 80)"
    if [ -n "$_mnt_hits" ]; then
      printf '%s\n' "$_mnt_hits"
    else
      printf '%s\n' '[none matching]'
    fi
  else
    printf '%s\n' '[unavailable]'
  fi

  sub_hdr "Storage Summary (df -h, bounded)"
  if command -v df >/dev/null 2>&1; then
    df -h 2>/dev/null | head -n 40 || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '[unavailable]'
  fi
}

collect_section_power() {
  section_hdr "3. SLEEP & POWER BASELINE"

  sub_hdr "Kernel Modules (pm_keep_c29 / rdbg check)"
  if [ -r /proc/modules ]; then
    _pm_hit="$(grep -E '^(pm_keep|rdbg)[[:space:]]' /proc/modules 2>/dev/null)"
    if [ -n "$_pm_hit" ]; then
      printf 'key_modules_loaded:\n%s\n' "$_pm_hit"
    else
      printf 'key_modules_loaded=[none matching pm_keep/rdbg]\n'
    fi
    printf 'proc_modules_head:\n'
    head -n 60 /proc/modules 2>/dev/null
  elif command -v lsmod >/dev/null 2>&1; then
    lsmod 2>/dev/null | head -n 60 || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '[unavailable]'
  fi

  sub_hdr "Kernel Sleep State & Suspend Stats"
  read_file_line "/sys/power/mem_sleep" "/sys/power/mem_sleep"
  read_file_line "/sys/power/state" "/sys/power/state"
  if [ -d /sys/power/suspend_stats ] && [ -r /sys/power/suspend_stats ]; then
    for _ss in /sys/power/suspend_stats/*; do
      [ -f "$_ss" ] || continue
      read_file_line "suspend_stats.$(basename "$_ss")" "$_ss"
    done
  elif [ -r /sys/power/suspend_stats ]; then
    head -n 40 /sys/power/suspend_stats 2>/dev/null
  else
    printf 'suspend_stats=[unavailable]\n'
  fi

  sub_hdr "Pogo & Power Properties / Daemon Process Check"
  read_prop_safe "persist.elish.pogo_kb.enable"
  read_prop_safe "init.svc.pogo_kb_daemon"
  read_prop_safe "init.svc.ampguard"
  read_prop_safe "init.svc.kb_supervisor"
  read_file_line "xiaomi_keyboard_conn_status" "/sys/devices/platform/soc/soc:xiaomi_keyboard/xiaomi_keyboard_conn_status"

  if [ -r /data/adb/modules/elish_power_ab/config.conf ]; then
    printf 'elish_power_ab_config:\n'
    cat /data/adb/modules/elish_power_ab/config.conf 2>/dev/null
  else
    printf 'elish_power_ab_config=[unavailable or not installed]\n'
  fi

  if [ "$DIAG_ENV_MODE" = "android" ] && command -v ps >/dev/null 2>&1; then
    _ps_out="$(ps -ef 2>/dev/null || ps -A 2>/dev/null || ps 2>/dev/null)"
    _ps_hits="$(printf '%s\n' "$_ps_out" | grep -E 'pogo_kb|pogo|nanosic|keyboard|misound|amp_guard|ampguard|inotifyd' | grep -v grep | head -n 40)"
    if [ -n "$_ps_hits" ]; then
      printf 'matching_processes:\n%s\n' "$_ps_hits"
    else
      printf 'matching_processes=[none]\n'
    fi
  else
    printf 'matching_processes=[unavailable or non-android]\n'
  fi

  sub_hdr "Power Supply: Battery / USB / BMS (read-only)"
  if [ -d /sys/class/power_supply/battery ]; then
    for _bf in charge_counter capacity status health current_now voltage_now temp charge_full charge_full_design technology; do
      read_file_line "battery.$_bf" "/sys/class/power_supply/battery/$_bf"
    done
  else
    printf 'battery=[unavailable]\n'
  fi

  if [ -d /sys/class/power_supply/usb ]; then
    for _uf in online present type real_type usb_type current_now current_max voltage_now voltage_max input_current_limited; do
      if [ -e "/sys/class/power_supply/usb/$_uf" ]; then
        read_file_line "usb.$_uf" "/sys/class/power_supply/usb/$_uf"
      fi
    done
  else
    printf 'usb_supply=[unavailable]\n'
  fi

  if [ -d /sys/class/power_supply/bms ]; then
    for _mf in capacity charge_counter charge_full current_now voltage_now temp status; do
      if [ -e "/sys/class/power_supply/bms/$_mf" ]; then
        read_file_line "bms.$_mf" "/sys/class/power_supply/bms/$_mf"
      fi
    done
  else
    printf 'bms_supply=[unavailable]\n'
  fi

  sub_hdr "Wakeup Sources (bounded)"
  if [ -r /sys/kernel/debug/wakeup_sources ]; then
    head -n 80 /sys/kernel/debug/wakeup_sources 2>/dev/null
  elif [ -r /d/wakeup_sources ]; then
    head -n 80 /d/wakeup_sources 2>/dev/null
  elif [ -d /sys/class/wakeup ]; then
    _wk_any="0"
    for _w in /sys/class/wakeup/*; do
      [ -d "$_w" ] || continue
      _wk_any="1"
      printf '%s: name=%s active=%s events=%s wakeup=%s total_ms=%s prevent_ms=%s\n' \
        "$(basename "$_w")" \
        "$(head -n 1 "$_w/name" 2>/dev/null | tr -d '\r')" \
        "$(head -n 1 "$_w/active_count" 2>/dev/null | tr -d '\r')" \
        "$(head -n 1 "$_w/event_count" 2>/dev/null | tr -d '\r')" \
        "$(head -n 1 "$_w/wakeup_count" 2>/dev/null | tr -d '\r')" \
        "$(head -n 1 "$_w/total_time_ms" 2>/dev/null | tr -d '\r')" \
        "$(head -n 1 "$_w/prevent_suspend_time_ms" 2>/dev/null | tr -d '\r')"
    done | head -n 80
    if [ "$_wk_any" = "0" ]; then
      printf '%s\n' '[unavailable]'
    fi
  else
    printf '%s\n' '[unavailable]'
  fi

  sub_hdr "dumpsys power & deviceidle (bounded summary)"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v dumpsys >/dev/null 2>&1; then
    printf '[dumpsys power]\n'
    dumpsys power </dev/null 2>/dev/null \
      | grep -E 'mWakefulness|Display Power|mHolding|Wake Locks|Suspend Blockers|mLastSleepReason|mStayOn|mBootCompleted|mIsPowered|mPlugType|mBatteryLevel|PARTIAL_WAKE_LOCK|DOZE' \
      | head -n 100 || printf '%s\n' '[unavailable]'
    printf '\n[dumpsys deviceidle]\n'
    dumpsys deviceidle </dev/null 2>/dev/null \
      | grep -E 'mLightEnabled|mDeepEnabled|mState=|mLightState=|mScreenOn|mCharging|mForceIdle|mInactiveTimeout|mDeepInactiveTimeout|mNextAlarmTime' \
      | head -n 60 || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '[unavailable]'
  fi
}

collect_section_pogo_usb() {
  section_hdr "4. POGO MAGNETIC KEYBOARD & USB (a600000.ssusb / xHCI / Type-C / HID)"

  sub_hdr "device_features/elish.xml Integrity & Keyboard Flags"
  safe_ls_entry "/product/etc/device_features/elish.xml"
  printf 'sha256: %s\n' "$(read_sha256_safe "/product/etc/device_features/elish.xml")"
  if [ -r /product/etc/device_features/elish.xml ]; then
    grep -nE 'support_(iic|usb)_keyboard|support_sound_assist|keyboard|pogo|stylus|pen' /product/etc/device_features/elish.xml 2>/dev/null \
      | head -n 60 || printf '%s\n' '[none matching]'
  else
    printf '%s\n' '[unavailable]'
  fi

  sub_hdr "elish_pogo_usb Module State & Boot-ID Verification (read-only)"
  if [ -d /data/adb/modules/elish_pogo_usb ]; then
    safe_ls_entry "/data/adb/modules/elish_pogo_usb"
    printf 'module_elish_xml_sha256: %s\n' "$(read_sha256_safe "/data/adb/modules/elish_pogo_usb/system/product/etc/device_features/elish.xml")"
    if [ -r /proc/mounts ]; then
      grep 'elish\.xml' /proc/mounts 2>/dev/null || printf 'elish_xml_bind_mount=[not found in /proc/mounts]\n'
    fi
    if [ -r /data/local/tmp/elish_pogo_usb_mount.log ]; then
      _log_bid="$(sed -n 's/^boot_id=//p' /data/local/tmp/elish_pogo_usb_mount.log 2>/dev/null | head -n 1 | tr -d '\r')"
      _cur_bid="$(head -n 1 /proc/sys/kernel/random/boot_id 2>/dev/null | tr -d '\r')"
      printf 'mount_log_boot_id=%s\n' "${_log_bid:-[missing]}"
      if [ -n "$_cur_bid" ] && [ "$_log_bid" = "$_cur_bid" ]; then
        printf 'boot_id_match=PASS\n'
      else
        printf 'boot_id_match=MISMATCH_OR_UNAVAILABLE\n'
      fi
    fi
  else
    printf '%s\n' 'elish_pogo_usb=[not installed or requires root]'
  fi

  sub_hdr "a600000.ssusb Controller & Power Management (read-only)"
  if [ -d /sys/devices/platform/soc/a600000.ssusb ]; then
    for _sf in power/control power/runtime_status power/runtime_active_time power/runtime_suspended_time power/autosuspend_delay_ms mode role; do
      if [ -e "/sys/devices/platform/soc/a600000.ssusb/$_sf" ]; then
        read_file_line "a600000.ssusb/$_sf" "/sys/devices/platform/soc/a600000.ssusb/$_sf"
      fi
    done
    for _xh in /sys/devices/platform/soc/a600000.ssusb/*dwc3*/xhci* /sys/devices/platform/soc/a600000.ssusb/*xhci*; do
      [ -d "$_xh" ] || continue
      printf '[xhci] %s\n' "$_xh"
      for _xf in power/control power/runtime_status power/autosuspend_delay_ms; do
        if [ -e "$_xh/$_xf" ]; then
          read_file_line "  $_xf" "$_xh/$_xf"
        fi
      done
    done
  else
    printf '%s\n' '/sys/devices/platform/soc/a600000.ssusb: [unavailable]'
  fi

  sub_hdr "USB Bus & xHCI Root-Hub Inventory (read-only; serial sysfs explicitly skipped)"
  if [ -d /sys/bus/usb/devices ]; then
    _usb_any="0"
    for _ud in /sys/bus/usb/devices/*; do
      [ -d "$_ud" ] || continue
      if [ ! -e "$_ud/idVendor" ] && [ ! -e "$_ud/authorized_default" ] && [ ! -e "$_ud/authorized" ]; then
        continue
      fi
      _usb_any="1"
      printf '[usb] %s\n' "$(basename "$_ud")"
      # Explicit safe allowlist ONLY; NEVER read "$_ud/serial"
      for _uf in authorized authorized_default idVendor idProduct bDeviceClass bDeviceSubClass bDeviceProtocol speed busnum devnum manufacturer product configuration bMaxPower power/control power/runtime_status power/autosuspend_delay_ms; do
        if [ -r "$_ud/$_uf" ] && [ ! -d "$_ud/$_uf" ]; then
          _uval="$(head -n 1 "$_ud/$_uf" 2>/dev/null | tr -d '\r')"
          printf '  %s=%s\n' "$_uf" "$_uval"
        fi
      done
    done
    if [ "$_usb_any" = "0" ]; then
      printf '%s\n' '[no USB devices visible]'
    fi
  else
    printf '%s\n' '/sys/bus/usb/devices: [unavailable]'
  fi

  sub_hdr "Type-C Port Roles (/sys/class/typec, read-only)"
  if [ -d /sys/class/typec ]; then
    _tc_any="0"
    for _tp in /sys/class/typec/*; do
      [ -d "$_tp" ] || continue
      _tc_any="1"
      printf '[typec] %s\n' "$(basename "$_tp")"
      for _tf in data_role power_role port_type power_operation_mode preferred_role orientation vconn_source usb_typec_revision usb_power_delivery_revision; do
        if [ -r "$_tp/$_tf" ] && [ ! -d "$_tp/$_tf" ]; then
          read_file_line "  $_tf" "$_tp/$_tf"
        fi
      done
    done
    if [ "$_tc_any" = "0" ]; then
      printf '%s\n' '[no typec ports visible]'
    fi
  else
    printf '%s\n' '/sys/class/typec: [unavailable]'
  fi

  sub_hdr "HID & Input Devices (/sys/bus/hid/devices, /dev/input, /proc/bus/input/devices)"
  safe_ls_dir "/sys/bus/hid/devices"
  safe_ls_dir "/dev/input"
  if [ -r /proc/bus/input/devices ]; then
    grep -E '^[INHSPU]:' /proc/bus/input/devices 2>/dev/null | head -n 120 || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '/proc/bus/input/devices: [unavailable]'
  fi

  sub_hdr "dumpsys input (bounded keyboard/HID summary)"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v dumpsys >/dev/null 2>&1; then
    dumpsys input </dev/null 2>/dev/null \
      | grep -iE 'Event Hub State|Input Reader State|Device [0-9]+:|Identifier:|Vendor:|Product:|Classes:|KeyboardType:|KeyCharacterMap|Xiaomi|Pogo|3206|3ffc|nanosic|HID|Keyboard' \
      | head -n 150 || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '[unavailable]'
  fi

  sub_hdr "Filtered Kernel Log (dmesg, tail 250)"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v dmesg >/dev/null 2>&1; then
    _dm_out="$(dmesg </dev/null 2>/dev/null)"
    if [ -n "$_dm_out" ]; then
      _dm_hits="$(printf '%s\n' "$_dm_out" | grep -iE 'pogo|3206|3ffc|ssusb|dwc3|xhci|typec|pm8150b|pm_keep|suspend|mem_sleep|nanosic|xiaomi_keyboard|over-current|vbus' | tail -n 250)"
      if [ -n "$_dm_hits" ]; then
        printf '%s\n' "$_dm_hits"
      else
        printf '%s\n' '[no matching dmesg entries]'
      fi
    else
      printf '%s\n' '[unavailable or requires root]'
    fi
  else
    printf '%s\n' '[unavailable]'
  fi
}

collect_section_audio_misound() {
  section_hdr "5. AUDIO / MISOUND / MULTI-APP VOLUME / ELISH_DASHUOSHU_INIT"

  sub_hdr "MiSound.apk Integrity & SELinux Context"
  safe_ls_dir "/product/priv-app/MiSound"
  printf 'size: %s\n' "$(read_size_safe "/product/priv-app/MiSound/MiSound.apk")"
  printf 'sha256: %s\n' "$(read_sha256_safe "/product/priv-app/MiSound/MiSound.apk")"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v pm >/dev/null 2>&1; then
    printf 'pm_path: %s\n' "$(pm path com.miui.misound </dev/null 2>/dev/null || printf '[unavailable]')"
  else
    printf 'pm_path: [unavailable]\n'
  fi

  sub_hdr "AppOps SYSTEM_ALERT_WINDOW & SoundField Settings (read-only)"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v cmd >/dev/null 2>&1; then
    printf '[cmd appops get --user 0 com.miui.misound SYSTEM_ALERT_WINDOW]\n'
    cmd appops get --user 0 com.miui.misound SYSTEM_ALERT_WINDOW </dev/null 2>/dev/null || printf '%s\n' '[unavailable]'
  elif [ "$DIAG_ENV_MODE" = "android" ] && command -v appops >/dev/null 2>&1; then
    printf '[appops get com.miui.misound SYSTEM_ALERT_WINDOW]\n'
    appops get com.miui.misound SYSTEM_ALERT_WINDOW </dev/null 2>/dev/null || printf '%s\n' '[unavailable]'
  else
    printf 'appops=[unavailable]\n'
  fi

  if [ "$DIAG_ENV_MODE" = "android" ] && command -v settings >/dev/null 2>&1; then
    printf 'global.sound_assist_key=%s\n' "$(settings get global sound_assist_key </dev/null 2>/dev/null || printf '[unavailable]')"
    printf 'global.key_ignore_music_focus_req=%s\n' "$(settings get global key_ignore_music_focus_req </dev/null 2>/dev/null || printf '[unavailable]')"
    printf 'system.sound_assist_key=%s\n' "$(settings get system sound_assist_key </dev/null 2>/dev/null || printf '[unavailable]')"
    for _sk in amp_label amp_map amp_mode bass_boost bass_level dap_result eq_bands eq_preset gains loudness loudness_gain reverb reverb_preset volume; do
      printf 'global.elish.soundfield.%s=%s\n' "$_sk" "$(settings get global "elish.soundfield.$_sk" </dev/null 2>/dev/null || printf '[unavailable]')"
    done
  else
    printf 'settings=[unavailable]\n'
  fi

  sub_hdr "Full-ROM elish_dashuoshu_init Presence, Context & Service Prop"
  safe_ls_entry "/product/etc/init/elish_dashuoshu_init.rc"
  safe_ls_entry "/product/etc/init/elish_dashuoshu_init.sh"
  read_prop_safe "init.svc.elish_dashuoshu_init"

  sub_hdr "dumpsys package com.miui.misound (bounded)"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v dumpsys >/dev/null 2>&1; then
    dumpsys package com.miui.misound </dev/null 2>/dev/null \
      | grep -E 'Package \[|versionCode=|versionName=|codePath=|resourcePath=|flags=|pkgFlags=|privateFlags=|userId=|SYSTEM_ALERT_WINDOW|INTERNAL_SYSTEM_WINDOW|firstInstallTime=|lastUpdateTime=|hidden=|stopped=|enabled=' \
      | head -n 100 || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '[unavailable]'
  fi

  sub_hdr "dumpsys audio & media.audio_flinger (bounded summary)"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v dumpsys >/dev/null 2>&1; then
    printf '[dumpsys audio]\n'
    dumpsys audio </dev/null 2>/dev/null \
      | grep -iE 'Stream|Volume|mDevices|Active|AudioMode|Speaker|Bluetooth|USB|SoundField|MiSound|mMasterMute|SafeMediaVolume|Focus' \
      | head -n 100 || printf '%s\n' '[unavailable]'
    printf '\n[dumpsys media.audio_flinger]\n'
    dumpsys media.audio_flinger </dev/null 2>/dev/null \
      | grep -iE 'Output thread|Standby|Sample rate|HAL|Device|Active|Tracks|Effect|LoudnessEnhancer|PresetReverb|Dolby|DAP|SoundField|Clients' \
      | head -n 100 || printf '%s\n' '[unavailable]'
  else
    printf '%s\n' '[unavailable]'
  fi

  sub_hdr "Filtered Logcat (logcat -d, tail 250)"
  if [ "$DIAG_ENV_MODE" = "android" ] && command -v logcat >/dev/null 2>&1; then
    _lc_hits="$(logcat -d -v threadtime </dev/null 2>/dev/null \
      | grep -iE 'MiSound|SoundField|VolumeDialog|MiuiKeyboard|pogo_kb|elish_|ElishInit|ElishSoundRestore|ElishVolFix|ElishDapEq|MediaVolumeConr|tryAddViewToWindow|VolumeUIService|USBKeyboard|IICKeyboard|PadKeyboard|nanosic|3206' \
      | tail -n 250)"
    if [ -n "$_lc_hits" ]; then
      printf '%s\n' "$_lc_hits"
    else
      printf '%s\n' '[no matching logcat entries or unavailable]'
    fi
  else
    printf '%s\n' '[unavailable]'
  fi
}

collect_all_sections() {
  collect_section_metadata
  collect_section_os_ksu
  collect_section_power
  collect_section_pogo_usb
  collect_section_audio_misound
  printf '\n=== END OF ELISH DIAGNOSTIC REPORT ===\n'
}

# ------------------------------------------------------------------------------
# Main execution
# ------------------------------------------------------------------------------
if ! validate_and_prepare_out_dir "$DIAG_OUT_DIR"; then
  exit 1
fi

detect_environment
init_dynamic_redaction

DIAG_TS="$(date '+%Y%m%d_%H%M%S' 2>/dev/null || printf 'unknown_time')"
DIAG_OUT_FILE="${DIAG_OUT_DIR}/elish_diag_${DIAG_TS}.txt"
if [ -e "$DIAG_OUT_FILE" ] || [ -L "$DIAG_OUT_FILE" ]; then
  DIAG_OUT_FILE="${DIAG_OUT_DIR}/elish_diag_${DIAG_TS}_$$.txt"
fi
if [ -e "$DIAG_OUT_FILE" ] || [ -L "$DIAG_OUT_FILE" ]; then
  printf '%s\n' "ERROR: Refusing to overwrite existing output file or symlink." >&2
  exit 1
fi

umask 077
collect_all_sections | redact_stream > "$DIAG_OUT_FILE"

if [ ! -f "$DIAG_OUT_FILE" ] || [ ! -s "$DIAG_OUT_FILE" ]; then
  printf '%s\n' "ERROR: Diagnostic report was not written cleanly." >&2
  exit 1
fi

DIAG_BYTES="$(wc -c < "$DIAG_OUT_FILE" 2>/dev/null | tr -d ' \t\r\n')"
DIAG_LINES="$(wc -l < "$DIAG_OUT_FILE" 2>/dev/null | tr -d ' \t\r\n')"
printf 'OK: Elish diagnostic report written (%s lines, %s bytes): %s\n' \
  "${DIAG_LINES:-0}" "${DIAG_BYTES:-0}" "$DIAG_OUT_FILE" | redact_stream
exit 0
