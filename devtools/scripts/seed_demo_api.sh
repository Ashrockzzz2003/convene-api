#!/usr/bin/env bash
# Seed demo data via Cloud Run / local API using the platform super-admin.
#
# Prerequisites:
#   1. just reset-demo   (or apply reset_demo.sql + seed_platform_admin.sql + seed_acl_verticals.sql)
#   2. API reachable
#
# Usage:
#   BASE_URL=https://your-service.run.app ./devtools/scripts/seed_demo_api.sh
#   # or
#   just seed-demo
#
# Login: admin@gmail.com / acmamrita
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

BASE_URL="${BASE_URL:-http://localhost:8080}"
API="${BASE_URL%/}/api/v1"
COOKIE_JAR="$(mktemp)"
trap 'rm -f "$COOKIE_JAR"' EXIT

# Stable org IDs from seed_acl_verticals.sql
ORG_HALL='0198c2d1-0000-7000-8000-000000000001'
ORG_TRANSPORT='0198c2d1-0000-7000-8000-000000000002'
ORG_ACCOM='0198c2d1-0000-7000-8000-000000000003'
ORG_PR='0198c2d1-0000-7000-8000-000000000004'
ORG_DESIGN='0198c2d1-0000-7000-8000-000000000005'
ORG_FINANCE='0198c2d1-0000-7000-8000-000000000006'
ORG_FOOD='0198c2d1-0000-7000-8000-000000000007'
ORG_SPONSOR='0198c2d1-0000-7000-8000-000000000008'

# slug|org_id|display name
ORGS=(
  "hall|${ORG_HALL}|Hall"
  "transport|${ORG_TRANSPORT}|Transport"
  "accommodation|${ORG_ACCOM}|Accommodation"
  "pr|${ORG_PR}|PR"
  "design|${ORG_DESIGN}|Design"
  "finance|${ORG_FINANCE}|Finance"
  "food|${ORG_FOOD}|Food"
  "sponsor|${ORG_SPONSOR}|Sponsor"
)

json_field() {
  python3 -c 'import json,sys; d=json.load(sys.stdin); print(d'"$1"')'
}

api() {
  local method="$1" path="$2"
  shift 2
  /usr/bin/curl -sS -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
    -X "$method" "${API}${path}" \
    -H 'Content-Type: application/json' \
    -H 'Accept: application/json' \
    "$@"
}

api_raw() {
  local method="$1" path="$2"
  shift 2
  /usr/bin/curl -sS -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
    -X "$method" "${API}${path}" \
    "$@"
}

echo "==> Login as platform admin @ ${API}"
LOGIN=$(api POST /auth/login -d '{"email":"admin@gmail.com","password":"acmamrita"}')
echo "$LOGIN" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("error") is None, d; print("user", d["data"]["user"]["email"], "platform_admin=", d["data"]["user"]["is_platform_administrator"])'

echo "==> Org admin + member accounts (8 verticals × 2)"
HALL_MEMBER_ID=""
TRANSPORT_MEMBER_ID=""
for entry in "${ORGS[@]}"; do
  IFS='|' read -r slug org_id label <<< "$entry"
  ADMIN_EMAIL="${slug}.admin@example.com"
  MEMBER_EMAIL="${slug}.member@example.com"
  A=$(api POST /staff -d "{\"name\":\"${label} Admin\",\"email\":\"${ADMIN_EMAIL}\",\"org_ids\":[\"${org_id}\"],\"org_role\":\"admin\"}")
  M=$(api POST /staff -d "{\"name\":\"${label} Member\",\"email\":\"${MEMBER_EMAIL}\",\"org_ids\":[\"${org_id}\"],\"org_role\":\"member\"}")
  echo "$A" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("error") is None, d; print(" ", d["data"]["email"], d["data"]["orgs"][0]["role"])'
  echo "$M" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("error") is None, d; print(" ", d["data"]["email"], d["data"]["orgs"][0]["role"])'
  if [[ "$slug" == "hall" ]]; then
    HALL_MEMBER_ID=$(echo "$M" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
  fi
  if [[ "$slug" == "transport" ]]; then
    TRANSPORT_MEMBER_ID=$(echo "$M" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
  fi
done

echo "==> Venues (3)"
V1=$(api POST /venue -d "{\"org_id\":\"${ORG_HALL}\",\"name\":\"Main Auditorium\",\"description\":\"Primary stage\"}")
V2=$(api POST /venue -d "{\"org_id\":\"${ORG_HALL}\",\"name\":\"Seminar Hall B\",\"description\":\"Breakout\"}")
V3=$(api POST /venue -d "{\"org_id\":\"${ORG_HALL}\",\"name\":\"Open Lawn\",\"description\":\"Outdoor\"}")
V1_ID=$(echo "$V1" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
V2_ID=$(echo "$V2" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
V3_ID=$(echo "$V3" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
echo "  venues: $V1_ID $V2_ID $V3_ID"

START1=$(python3 -c 'from datetime import datetime,timedelta,timezone; n=datetime.now(timezone.utc); print((n+timedelta(days=7)).strftime("%Y-%m-%dT10:00:00Z"))')
END1=$(python3 -c 'from datetime import datetime,timedelta,timezone; n=datetime.now(timezone.utc); print((n+timedelta(days=7)).strftime("%Y-%m-%dT12:00:00Z"))')
START2=$(python3 -c 'from datetime import datetime,timedelta,timezone; n=datetime.now(timezone.utc); print((n+timedelta(days=8)).strftime("%Y-%m-%dT14:00:00Z"))')
END2=$(python3 -c 'from datetime import datetime,timedelta,timezone; n=datetime.now(timezone.utc); print((n+timedelta(days=8)).strftime("%Y-%m-%dT16:00:00Z"))')
START3=$(python3 -c 'from datetime import datetime,timedelta,timezone; n=datetime.now(timezone.utc); print((n+timedelta(days=9)).strftime("%Y-%m-%dT09:00:00Z"))')
END3=$(python3 -c 'from datetime import datetime,timedelta,timezone; n=datetime.now(timezone.utc); print((n+timedelta(days=9)).strftime("%Y-%m-%dT11:00:00Z"))')

echo "==> Events (3)"
E1=$(api POST /event -d "{\"venue_id\":\"${V1_ID}\",\"name\":\"Keynote\",\"description\":\"Opening keynote\",\"start_at\":\"${START1}\",\"end_at\":\"${END1}\"}")
E2=$(api POST /event -d "{\"venue_id\":\"${V2_ID}\",\"name\":\"Workshop Track\",\"description\":\"Hands-on\",\"start_at\":\"${START2}\",\"end_at\":\"${END2}\"}")
E3=$(api POST /event -d "{\"venue_id\":\"${V3_ID}\",\"name\":\"Evening Social\",\"description\":\"Networking\",\"start_at\":\"${START3}\",\"end_at\":\"${END3}\"}")
E1_ID=$(echo "$E1" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
E2_ID=$(echo "$E2" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
E3_ID=$(echo "$E3" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
echo "  events: $E1_ID $E2_ID $E3_ID"

EXP1=$(python3 -c 'from datetime import datetime,timedelta,timezone; print((datetime.now(timezone.utc)+timedelta(days=5)).strftime("%Y-%m-%dT08:30:00Z"))')
EXP2=$(python3 -c 'from datetime import datetime,timedelta,timezone; print((datetime.now(timezone.utc)+timedelta(days=6)).strftime("%Y-%m-%dT18:00:00Z"))')
EXP3=$(python3 -c 'from datetime import datetime,timedelta,timezone; print((datetime.now(timezone.utc)+timedelta(days=7)).strftime("%Y-%m-%dT09:15:00Z"))')

echo "==> Transport requests (3)"
T1=$(api POST /transport/new -d "{\"guest_name\":\"Alice Guest\",\"guest_email\":\"alice.guest@example.com\",\"pickup_location\":\"AIRPORT\",\"expected_at\":\"${EXP1}\"}")
T2=$(api POST /transport/new -d "{\"guest_name\":\"Bob Guest\",\"guest_email\":\"bob.guest@example.com\",\"pickup_location\":\"RAILWAY_STATION\",\"expected_at\":\"${EXP2}\"}")
T3=$(api POST /transport/new -d "{\"guest_name\":\"Cara Guest\",\"guest_email\":\"cara.guest@example.com\",\"pickup_location\":\"GOOGLE_MAPS_URL\",\"pickup_maps_url\":\"https://maps.google.com/?q=City+Center\",\"expected_at\":\"${EXP3}\"}")
T1_ID=$(echo "$T1" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
T2_ID=$(echo "$T2" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
T3_ID=$(echo "$T3" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
echo "  transport: $T1_ID $T2_ID $T3_ID"

echo "==> Accommodation pools + rooms + allotments"
P1=$(api POST /accommodation/pool -d '{"name":"Hotel Alpha","location":"North Campus"}')
P2=$(api POST /accommodation/pool -d '{"name":"Hostel Beta","location":"South Gate"}')
P1_ID=$(echo "$P1" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
P2_ID=$(echo "$P2" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
R1=$(api POST "/accommodation/pool/${P1_ID}/rooms" -d '{"number":"101","floor":"1","room_type":"SINGLE","capacity":1,"gender":"FEMALE","ac":true,"attached_bathroom":true}')
R2=$(api POST "/accommodation/pool/${P1_ID}/rooms" -d '{"number":"102","floor":"1","room_type":"TWIN","capacity":2,"gender":"MALE","ac":true,"attached_bathroom":true}')
R3=$(api POST "/accommodation/pool/${P2_ID}/rooms" -d '{"number":"D1","floor":"G","room_type":"DORMITORY","capacity":6,"gender":"MALE","ac":false,"attached_bathroom":false}')
R1_ID=$(echo "$R1" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
R2_ID=$(echo "$R2" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
R3_ID=$(echo "$R3" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
CI=$(python3 -c 'from datetime import datetime,timedelta,timezone; print((datetime.now(timezone.utc)+timedelta(days=6)).strftime("%Y-%m-%dT14:00:00Z"))')
CO=$(python3 -c 'from datetime import datetime,timedelta,timezone; print((datetime.now(timezone.utc)+timedelta(days=9)).strftime("%Y-%m-%dT11:00:00Z"))')
api POST "/accommodation/pool/${P1_ID}/rooms/${R1_ID}/allot" -d "{\"guest_name\":\"Alice Guest\",\"guest_email\":\"alice.guest@example.com\",\"check_in_at\":\"${CI}\",\"check_out_at\":\"${CO}\"}" >/dev/null
api POST "/accommodation/pool/${P1_ID}/rooms/${R2_ID}/allot" -d "{\"guest_name\":\"Bob Guest\",\"guest_email\":\"bob.guest@example.com\",\"check_in_at\":\"${CI}\",\"check_out_at\":\"${CO}\"}" >/dev/null
api POST "/accommodation/pool/${P2_ID}/rooms/${R3_ID}/allot" -d "{\"guest_name\":\"Cara Guest\",\"guest_email\":\"cara.guest@example.com\",\"check_in_at\":\"${CI}\",\"check_out_at\":\"${CO}\"}" >/dev/null
echo "  pools: $P1_ID $P2_ID rooms: $R1_ID $R2_ID $R3_ID"

echo "==> Posters (3) — draft / in-review / approved"
PO1=$(api POST /poster -d "{\"title\":\"Opening Banner\",\"details\":\"Main gate banner\",\"poster_type\":\"BANNER\",\"venue_id\":\"${V1_ID}\",\"event_id\":\"${E1_ID}\"}")
PO2=$(api POST /poster -d "{\"title\":\"Workshop Standee\",\"details\":\"Track B\",\"poster_type\":\"STANDEE\",\"venue_id\":\"${V2_ID}\",\"event_id\":\"${E2_ID}\"}")
PO3=$(api POST /poster -d "{\"title\":\"Social Media Kit\",\"details\":\"Stories pack\",\"poster_type\":\"SOCIAL\"}")
PO1_ID=$(echo "$PO1" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
PO2_ID=$(echo "$PO2" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
PO3_ID=$(echo "$PO3" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
api POST "/poster/${PO2_ID}/submit" -d '{}' >/dev/null
api POST "/poster/${PO3_ID}/submit" -d '{}' >/dev/null
api POST "/poster/${PO3_ID}/approve" >/dev/null
api POST "/poster/${PO2_ID}/comment" -d '{"body":"Please bump title size"}' >/dev/null
echo "  posters: draft=$PO1_ID review=$PO2_ID approved=$PO3_ID"

echo "==> Procurements (3) — draft / in-review / approved + bills"
PR1=$(api POST /procurement -d "{\"vertical_org_id\":\"${ORG_FOOD}\",\"title\":\"Catering day-1\",\"description\":\"Lunch boxes\",\"amount_cents\":150000,\"venue_id\":\"${V1_ID}\",\"event_id\":\"${E1_ID}\"}")
PR2=$(api POST /procurement -d "{\"vertical_org_id\":\"${ORG_FOOD}\",\"title\":\"Coffee station\",\"description\":\"Beans + cups\",\"amount_cents\":42000}")
PR3=$(api POST /procurement -d "{\"vertical_org_id\":\"${ORG_PR}\",\"title\":\"Print vendor\",\"description\":\"A3 posters\",\"amount_cents\":88000,\"venue_id\":\"${V2_ID}\"}")
PR1_ID=$(echo "$PR1" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
PR2_ID=$(echo "$PR2" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
PR3_ID=$(echo "$PR3" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
api POST "/procurement/${PR2_ID}/submit" -d '{"stage_assignees":[],"optional_reviewer_ids":[]}' >/dev/null
api POST "/procurement/${PR3_ID}/submit" -d '{"stage_assignees":[],"optional_reviewer_ids":[]}' >/dev/null
api POST "/procurement/${PR3_ID}/approve" >/dev/null
api POST "/procurement/${PR2_ID}/comment" -d '{"body":"Need GST invoice"}' >/dev/null

# Bills on approved procurement PR3: one draft, one submitted, one approved
BILL_FILE="$(mktemp)"
printf '%%PDF-1.4 demo bill receipt\n' > "$BILL_FILE"
B1=$(api_raw POST "/procurement/${PR3_ID}/bills" \
  -F "file=@${BILL_FILE};filename=receipt1.pdf;type=application/pdf" \
  -F "file_name=receipt1.pdf" \
  -F "file_type=application/pdf" \
  -F "amount_cents=25000")
B2=$(api_raw POST "/procurement/${PR3_ID}/bills" \
  -F "file=@${BILL_FILE};filename=receipt2.pdf;type=application/pdf" \
  -F "file_name=receipt2.pdf" \
  -F "file_type=application/pdf" \
  -F "amount_cents=12000")
B3=$(api_raw POST "/procurement/${PR3_ID}/bills" \
  -F "file=@${BILL_FILE};filename=receipt3.pdf;type=application/pdf" \
  -F "file_name=receipt3.pdf" \
  -F "file_type=application/pdf" \
  -F "amount_cents=5000")
rm -f "$BILL_FILE"
B1_ID=$(echo "$B1" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
B2_ID=$(echo "$B2" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
B3_ID=$(echo "$B3" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["id"])')
api POST "/procurement/bill/${B2_ID}/submit" -d '{"stage_assignees":[],"optional_reviewer_ids":[]}' >/dev/null
api POST "/procurement/bill/${B3_ID}/submit" -d '{"stage_assignees":[],"optional_reviewer_ids":[]}' >/dev/null
api POST "/procurement/bill/${B3_ID}/approve" >/dev/null
echo "  procurements: draft=$PR1_ID review=$PR2_ID approved=$PR3_ID"
echo "  bills: draft=$B1_ID review=$B2_ID approved=$B3_ID"

echo "==> Status updates (3)"
SU1=$(api POST /statusupdate -d "{\"org_id\":\"${ORG_HALL}\",\"target_type\":\"venue\",\"target_id\":\"${V1_ID}\",\"message\":\"AV check complete\",\"title\":\"Venue ready\",\"severity\":\"LOW\"}")
echo "$SU1" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("error") is None, d; print(" ", d["data"]["id"])'
SU2=$(api POST /statusupdate -d "{\"org_id\":\"${ORG_TRANSPORT}\",\"target_type\":\"transport_request\",\"target_id\":\"${T1_ID}\",\"message\":\"Driver assigned\",\"severity\":\"MEDIUM\"}")
echo "$SU2" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("error") is None, d; print(" ", d["data"]["id"])'
SU3=$(api POST /statusupdate -d "{\"org_id\":\"${ORG_PR}\",\"target_type\":\"poster\",\"target_id\":\"${PO3_ID}\",\"message\":\"Sent to print\",\"severity\":\"LOW\"}")
echo "$SU3" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("error") is None, d; print(" ", d["data"]["id"])'

echo "==> Staff allotments (3)"
api POST /staffallotment -d "{\"org_id\":\"${ORG_HALL}\",\"target_type\":\"venue\",\"target_id\":\"${V1_ID}\",\"user_id\":\"${HALL_MEMBER_ID}\",\"title\":\"Door check\"}" >/dev/null
api POST /staffallotment -d "{\"org_id\":\"${ORG_HALL}\",\"target_type\":\"event\",\"target_id\":\"${E1_ID}\",\"user_id\":\"${HALL_MEMBER_ID}\",\"title\":\"Keynote usher\"}" >/dev/null
api POST /staffallotment -d "{\"org_id\":\"${ORG_TRANSPORT}\",\"target_type\":\"transport_request\",\"target_id\":\"${T1_ID}\",\"user_id\":\"${TRANSPORT_MEMBER_ID}\",\"title\":\"Airport pickup\"}" >/dev/null

echo
echo "==> Done. Demo password after seed_demo_passwords.sql: acmamrita"
echo "    Platform: admin@gmail.com"
echo "    Per vertical: {slug}.admin@example.com (admin) / {slug}.member@example.com (member)"
echo "    API: ${API}"
echo "    Sample GETs:"
echo "      curl -b cookie.txt ${API}/venue"
echo "      curl -b cookie.txt ${API}/procurement"
echo "      curl -b cookie.txt ${API}/poster"
