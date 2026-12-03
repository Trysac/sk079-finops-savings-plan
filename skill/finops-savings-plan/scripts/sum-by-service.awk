# Sums daily_cost per service from a costs CSV (service,resource_id,daily_cost).
BEGIN { FS = ","; status = 0 }
{ gsub(/[ \t\r]/, "") }
NR == 1 {
  for (i = 1; i <= NF; i++) col[tolower($i)] = i
  if (!("service" in col) || !("daily_cost" in col)) {
    print "missing header columns" > "/dev/stderr"
    status = 2
    exit 2
  }
  next
}
NF > 0 {
  total[$(col["service"])] += $(col["daily_cost"])
  seen = 1
}
END {
  if (status == 2) exit 2
  for (name in total) printf "%s %.2f\n", name, total[name]
  exit 0
}
