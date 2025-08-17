#!/usr/bin/env bash
# verification script for availability and summary
set -euo pipefail
BASE=${BASE:-http://localhost:8000}
TODAY=${TODAY:-$(date -u +%F)}
OUTDIR=${OUTDIR:-/tmp/llm_hris_check}
mkdir -p "$OUTDIR"
echo "Date: $TODAY"
echo "1) /api/availability/summary (server-side summary):"
curl -s "$BASE/api/availability/summary" | jq '.' | tee "$OUTDIR/summary.json"

echo
echo "2) Total employees and full list:"
curl -s "$BASE/api/employees" | jq '.' | tee "$OUTDIR/employees.json"
TOTAL_EMP=$(jq 'length' "$OUTDIR/employees.json")
echo "Total employees: $TOTAL_EMP"

echo
echo "3) Global available via /api/availability (no dates) - employees without any assignments:"
curl -s "$BASE/api/availability" | jq '.' | tee "$OUTDIR/available_global.json"
AVAIL_GLOBAL=$(jq 'length' "$OUTDIR/available_global.json")
echo "Global available count (no dates): $AVAIL_GLOBAL"

echo
echo "4) Availability for today (date-windowed):"
curl -s "$BASE/api/availability?start_date=$TODAY&end_date=$TODAY" | jq '.' | tee "$OUTDIR/available_today.json"
AVAIL_TODAY=$(jq 'length' "$OUTDIR/available_today.json")
echo "Available today count: $AVAIL_TODAY"

echo
echo "5) Scanning assignments per employee to compute exact sets (overlap with date window $TODAY):"
> "$OUTDIR/assigned_list.json"
> "$OUTDIR/unavailable_list.json"
> "$OUTDIR/assigned_any_list.json"
ids=$(jq -r '.[].id' "$OUTDIR/employees.json")
assigned_any_count=0
assigned_any_names=()
unavailable_count=0
unavailable_names=()
for id in $ids; do
  name=$(jq -r --argjson id $id '.[] | select(.id==$id) | .name' "$OUTDIR/employees.json")
  DA=$(curl -s "$BASE/api/duty_assignments?employee_id=$id")
  # normalize null/empty to empty array for jq
  if [ -z "$DA" ] || [ "$DA" = "null" ]; then
    DA='[]'
  fi
  any_count=$(echo "$DA" | jq 'length')
  if [ "$any_count" -gt 0 ]; then
    assigned_any_count=$((assigned_any_count+1))
    assigned_any_names+=("$name")
  fi
  unavailable_overlap=$(echo "$DA" | jq --arg d "$TODAY" '[.[] | select((.start_date <= $d) and (.end_date >= $d) and ((.is_unavailable==true) or (.is_unavailable==1)))] | length')
  if [ "$unavailable_overlap" -gt 0 ]; then
    unavailable_count=$((unavailable_count+1))
    unavailable_names+=("$name")
  fi
done
unassigned_count=$((TOTAL_EMP - assigned_any_count))

echo
echo "Computed counts (scan):"
echo "- total employees: $TOTAL_EMP"
echo "- total_assignments (employees with >=1 assignment): $assigned_any_count"
echo "- available (global, no assignment): $unassigned_count"
echo "- unavailable (employees with >=1 assignment): $assigned_any_count"
echo "- unassigned (same as available): $unassigned_count"

echo
echo "Assigned (has any assignment) - count: $assigned_any_count"
for n in "${assigned_any_names[@]}"; do
  echo "  - $n"
done

echo
echo "Unavailable today (overlapping today and flagged unavailable) - count: $unavailable_count"
for n in "${unavailable_names[@]}"; do
  echo "  - $n"
done

jq -n --argjson total $TOTAL_EMP --argjson assign $assigned_any_count --argjson avail $unassigned_count --argjson unavail $unavailable_count '{total_employees: $total, total_assignments: $assign, available: $avail, unavailable: $unavail}' > "$OUTDIR/computed_summary.json"

echo
echo "Artifacts saved under $OUTDIR"
ls -la "$OUTDIR"
