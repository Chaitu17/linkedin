#!/bin/bash
# Seed script: creates users, connections, and posts to demonstrate timelines
# Then outputs the curl commands to fetch each user's timeline

BASE="http://localhost:8080"

echo "============================================"
echo "  SEEDING DATA FOR TIMELINE DEMO"
echo "============================================"
echo ""

# --- Create 5 users ---
echo ">>> Creating users..."
ALICE=$(curl -s -X POST $BASE/users -H "Content-Type: application/json" \
  -d '{"name":"Alice Johnson","profile_pic_url":"https://example.com/alice.jpg"}')
ALICE_ID=$(echo $ALICE | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])")
echo "  Alice ID: $ALICE_ID"

BOB=$(curl -s -X POST $BASE/users -H "Content-Type: application/json" \
  -d '{"name":"Bob Smith","profile_pic_url":"https://example.com/bob.jpg"}')
BOB_ID=$(echo $BOB | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])")
echo "  Bob ID: $BOB_ID"

CHARLIE=$(curl -s -X POST $BASE/users -H "Content-Type: application/json" \
  -d '{"name":"Charlie Kumar","profile_pic_url":"https://example.com/charlie.jpg"}')
CHARLIE_ID=$(echo $CHARLIE | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])")
echo "  Charlie ID: $CHARLIE_ID"

DIANA=$(curl -s -X POST $BASE/users -H "Content-Type: application/json" \
  -d '{"name":"Diana Ross","profile_pic_url":"https://example.com/diana.jpg"}')
DIANA_ID=$(echo $DIANA | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])")
echo "  Diana ID: $DIANA_ID"

EVE=$(curl -s -X POST $BASE/users -H "Content-Type: application/json" \
  -d '{"name":"Eve Williams","profile_pic_url":"https://example.com/eve.jpg"}')
EVE_ID=$(echo $EVE | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])")
echo "  Eve ID: $EVE_ID"

echo ""
echo ">>> Creating connections..."
# Connection graph:
#   Alice <-> Bob, Alice <-> Charlie, Alice <-> Diana
#   Bob <-> Charlie, Bob <-> Eve
#   Diana <-> Eve
#
# So timelines:
#   Alice sees: Bob, Charlie, Diana + self
#   Bob sees: Alice, Charlie, Eve + self
#   Charlie sees: Alice, Bob + self
#   Diana sees: Alice, Eve + self
#   Eve sees: Bob, Diana + self

curl -s -X POST $BASE/connections -H "Content-Type: application/json" \
  -d "{\"user_id_1\":\"$ALICE_ID\",\"user_id_2\":\"$BOB_ID\"}" > /dev/null
echo "  Alice <-> Bob"

curl -s -X POST $BASE/connections -H "Content-Type: application/json" \
  -d "{\"user_id_1\":\"$ALICE_ID\",\"user_id_2\":\"$CHARLIE_ID\"}" > /dev/null
echo "  Alice <-> Charlie"

curl -s -X POST $BASE/connections -H "Content-Type: application/json" \
  -d "{\"user_id_1\":\"$ALICE_ID\",\"user_id_2\":\"$DIANA_ID\"}" > /dev/null
echo "  Alice <-> Diana"

curl -s -X POST $BASE/connections -H "Content-Type: application/json" \
  -d "{\"user_id_1\":\"$BOB_ID\",\"user_id_2\":\"$CHARLIE_ID\"}" > /dev/null
echo "  Bob <-> Charlie"

curl -s -X POST $BASE/connections -H "Content-Type: application/json" \
  -d "{\"user_id_1\":\"$BOB_ID\",\"user_id_2\":\"$EVE_ID\"}" > /dev/null
echo "  Bob <-> Eve"

curl -s -X POST $BASE/connections -H "Content-Type: application/json" \
  -d "{\"user_id_1\":\"$DIANA_ID\",\"user_id_2\":\"$EVE_ID\"}" > /dev/null
echo "  Diana <-> Eve"

echo ""
echo ">>> Creating posts (with delays for distinct timestamps)..."

# Posts in chronological order (oldest first):
curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$BOB_ID\",\"text\":\"Just joined LinkedIn! Excited to connect with everyone.\",\"image_url\":\"\"}" > /dev/null
echo "  [1] Bob: Just joined LinkedIn!..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$ALICE_ID\",\"text\":\"Thrilled to announce I've started a new position as Senior Engineer at Google!\",\"image_url\":\"https://img.com/google-badge.jpg\"}" > /dev/null
echo "  [2] Alice: New position at Google..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$CHARLIE_ID\",\"text\":\"Great article on system design - the fan-out problem is fascinating. How do you handle celebrity tweets at scale?\",\"image_url\":\"\"}" > /dev/null
echo "  [3] Charlie: System design article..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$DIANA_ID\",\"text\":\"Hosting a tech meetup this Friday! Topic: Distributed Systems. DM me for details.\",\"image_url\":\"https://img.com/meetup-flyer.png\"}" > /dev/null
echo "  [4] Diana: Tech meetup Friday..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$EVE_ID\",\"text\":\"Finally deployed our microservices to Kubernetes. What a journey!\",\"image_url\":\"\"}" > /dev/null
echo "  [5] Eve: Deployed to K8s..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$BOB_ID\",\"text\":\"Pro tip: Use a hybrid push/pull model for timelines. Push for regular users, pull for celebrities. Saves tons of writes!\",\"image_url\":\"\"}" > /dev/null
echo "  [6] Bob: Pro tip on timelines..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$ALICE_ID\",\"text\":\"Week 1 at Google done! The codebase is massive but the team is amazing.\",\"image_url\":\"\"}" > /dev/null
echo "  [7] Alice: Week 1 at Google..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$CHARLIE_ID\",\"text\":\"Hot take: Go is the best language for building backend services in 2026. Fight me.\",\"image_url\":\"\"}" > /dev/null
echo "  [8] Charlie: Go is the best..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$EVE_ID\",\"text\":\"Looking for recommendations on distributed tracing tools. OpenTelemetry vs Jaeger?\",\"image_url\":\"\"}" > /dev/null
echo "  [9] Eve: Tracing tools..."
sleep 0.05

curl -s -X POST $BASE/posts -H "Content-Type: application/json" \
  -d "{\"author_id\":\"$DIANA_ID\",\"text\":\"The meetup was a huge success! 50+ engineers showed up. Next one: Event-Driven Architecture.\",\"image_url\":\"https://img.com/meetup-photo.jpg\"}" > /dev/null
echo "  [10] Diana: Meetup was a success..."
sleep 0.2

echo ""
echo "============================================"
echo "  DATA SEEDED SUCCESSFULLY!"
echo "============================================"
echo ""
echo "Connection Graph:"
echo "  Alice <-> Bob, Charlie, Diana"
echo "  Bob <-> Alice, Charlie, Eve"
echo "  Charlie <-> Alice, Bob"
echo "  Diana <-> Alice, Eve"
echo "  Eve <-> Bob, Diana"
echo ""
echo "============================================"
echo "  FETCHING TIMELINES"
echo "============================================"
echo ""

echo "--- ALICE's Timeline (sees: Bob, Charlie, Diana + self) ---"
echo "curl: GET $BASE/users/$ALICE_ID/timeline?page=0&size=10"
curl -s "$BASE/users/$ALICE_ID/timeline?page=0&size=10" | python3 -m json.tool
echo ""

echo "--- BOB's Timeline (sees: Alice, Charlie, Eve + self) ---"
echo "curl: GET $BASE/users/$BOB_ID/timeline?page=0&size=10"
curl -s "$BASE/users/$BOB_ID/timeline?page=0&size=10" | python3 -m json.tool
echo ""

echo "--- CHARLIE's Timeline (sees: Alice, Bob + self) ---"
echo "curl: GET $BASE/users/$CHARLIE_ID/timeline?page=0&size=10"
curl -s "$BASE/users/$CHARLIE_ID/timeline?page=0&size=10" | python3 -m json.tool
echo ""

echo "--- DIANA's Timeline (sees: Alice, Eve + self) ---"
echo "curl: GET $BASE/users/$DIANA_ID/timeline?page=0&size=10"
curl -s "$BASE/users/$DIANA_ID/timeline?page=0&size=10" | python3 -m json.tool
echo ""

echo "--- EVE's Timeline (sees: Bob, Diana + self) ---"
echo "curl: GET $BASE/users/$EVE_ID/timeline?page=0&size=10"
curl -s "$BASE/users/$EVE_ID/timeline?page=0&size=10" | python3 -m json.tool
echo ""

echo "============================================"
echo "  CURL COMMANDS FOR MANUAL TESTING"
echo "============================================"
echo ""
echo "# Fetch Alice's timeline:"
echo "curl -s 'http://localhost:8080/users/$ALICE_ID/timeline?page=0&size=10' | python3 -m json.tool"
echo ""
echo "# Fetch Bob's timeline:"
echo "curl -s 'http://localhost:8080/users/$BOB_ID/timeline?page=0&size=10' | python3 -m json.tool"
echo ""
echo "# Fetch Charlie's timeline:"
echo "curl -s 'http://localhost:8080/users/$CHARLIE_ID/timeline?page=0&size=10' | python3 -m json.tool"
echo ""
echo "# Fetch Diana's timeline:"
echo "curl -s 'http://localhost:8080/users/$DIANA_ID/timeline?page=0&size=10' | python3 -m json.tool"
echo ""
echo "# Fetch Eve's timeline:"
echo "curl -s 'http://localhost:8080/users/$EVE_ID/timeline?page=0&size=10' | python3 -m json.tool"
echo ""
echo "# Paginated (page 0, 3 per page):"
echo "curl -s 'http://localhost:8080/users/$ALICE_ID/timeline?page=0&size=3' | python3 -m json.tool"
echo ""
echo "# Page 2:"
echo "curl -s 'http://localhost:8080/users/$ALICE_ID/timeline?page=1&size=3' | python3 -m json.tool"
echo ""
echo "============================================"
echo "  DONE"
echo "============================================"

