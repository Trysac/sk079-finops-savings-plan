# Detects SK079-R04 (idle) and SK079-R06 (no owner) in an inventory CSV.
BEGIN { FS = ","; status = 0 }
{ gsub(/[ \t\r]/, "") }
NR == 1 {
  for (i = 1; i <= NF; i++) col[tolower($i)] = i
  if (!("resource_id" in col) || !("type" in col)) {
    print "missing header columns" > "/dev/stderr"
    status = 2
    exit 2
  }
  next
}
NF > 0 {
  id = $(col["resource_id"])
  kind = tolower($(col["type"]))
  cpu = ("cpu_avg_pct" in col) ? $(col["cpu_avg_pct"]) : ""
  net = ("network_mbps" in col) ? $(col["network_mbps"]) : ""
  owner = ("owner" in col) ? $(col["owner"]) : ""
  if (kind != "storage" && kind != "disk" && kind != "volume" && kind != "ebs" && kind != "s3" && kind != "bucket" && kind != "blob" && cpu != "" && cpu + 0 < 2 && (net == "" || net + 0 < 0.1)) {
    print FILENAME ":" NR ": SK079-R04 idle resource " id
    if (status == 0) status = 1
  }
  if (owner == "") {
    print FILENAME ":" NR ": SK079-R06 resource without owner " id
    if (status == 0) status = 1
  }
}
END { exit status }
