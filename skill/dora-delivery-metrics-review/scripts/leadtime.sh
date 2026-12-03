#!/bin/sh
# leadtime.sh: lead time median plus rules SK063-R01, R05 and R06 on a deploys CSV.
# Usage: leadtime.sh deploys.csv   Exit: 0 no findings, 1 findings, 2 usage error.
if [ "$#" -ne 1 ] || [ ! -r "$1" ]; then
  echo "usage: leadtime.sh <deploys.csv>" >&2
  exit 2
fi
file=$1
awk -F, -v file="$file" '
function dayno(y, m, d,   era, yoe, doy, doe, mp) {
  if (m <= 2) y--
  era = int(y / 400)
  yoe = y - era * 400
  mp = (m + 9) % 12
  doy = int((153 * mp + 2) / 5) + d - 1
  doe = yoe * 365 + int(yoe / 4) - int(yoe / 100) + doy
  return era * 146097 + doe
}
function stamp(s,   y, m, d, h, i, sec, rest, off, sign) {
  gsub(/[\t\r"]/, "", s)
  sub(/^ +/, "", s)
  sub(/ /, "T", s)
  if (s !~ /^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]/) return -1
  y = substr(s, 1, 4) + 0; m = substr(s, 6, 2) + 0; d = substr(s, 9, 2) + 0
  if (m < 1 || m > 12 || d < 1 || d > 31) return -1
  h = 0; i = 0; sec = 0; off = 0
  if (length(s) >= 19) {
    h = substr(s, 12, 2) + 0; i = substr(s, 15, 2) + 0; sec = substr(s, 18, 2) + 0
    rest = substr(s, 20)
    sub(/^\.[0-9]+/, "", rest)
    if (rest ~ /^[+-][0-9][0-9]:?[0-9][0-9]$/) {
      sign = (substr(rest, 1, 1) == "-") ? -1 : 1
      gsub(/:/, "", rest)
      off = sign * (substr(rest, 2, 2) * 3600 + substr(rest, 4, 2) * 60)
    }
  }
  return dayno(y, m, d) * 86400 + h * 3600 + i * 60 + sec - off
}
NR == 1 {
  for (i = 1; i <= NF; i++) {
    name = tolower($i)
    gsub(/[ \r"]/, "", name)
    sub("^\357\273\277", "", name)
    if (name == "commit_at") cc = i
    if (name == "deploy_at") dc = i
  }
  if (!cc || !dc) {
    print file ":1: missing commit_at or deploy_at column" > "/dev/stderr"
    usage = 1
    exit 2
  }
  next
}
$0 != "" {
  rows++
  a = stamp($cc)
  b = stamp($dc)
  if (a < 0 || b < 0) {
    printf "%s:%d: SK063-R06 unparseable commit_at or deploy_at\n", file, NR
    found = 1
  } else if (b < a) {
    printf "%s:%d: SK063-R06 deploy_at is earlier than commit_at\n", file, NR
    found = 1
  } else {
    n++
    lead[n] = (b - a) / 3600
  }
}
END {
  if (usage) exit 2
  if (rows == 0) {
    print file ":1: no data rows" > "/dev/stderr"
    exit 2
  }
  if (rows < 20) {
    printf "%s:1: SK063-R05 only %d deploys; every metric is unreliable\n", file, rows
    found = 1
  }
  if (n > 0) {
    for (i = 2; i <= n; i++) {
      t = lead[i]
      for (j = i - 1; j >= 1 && lead[j] > t; j--) lead[j + 1] = lead[j]
      lead[j + 1] = t
    }
    if (n % 2) med = lead[(n + 1) / 2]
    else med = (lead[n / 2] + lead[n / 2 + 1]) / 2
    printf "info: lead time median %.2f hours over %d samples\n", med, n
    if (med > 168) {
      printf "%s:1: SK063-R01 median lead time %.2f h is above 168 h\n", file, med
      found = 1
    }
  }
  exit found
}
' "$file"
