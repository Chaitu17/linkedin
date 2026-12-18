#!/bin/bash
# Test script for LinkedIn backend - covers all main flows
set -e

BASE="http://localhost:8080"

echo "=== 1. CREATE USERS ==="
echo "--- Creating Alice ---"
ALICE=$(curl -s -X POST $BASE/users -H "Content-Type: application/json" -d '{"name":"Alice","profile_pic_url":"http://pic.com/alice.jpg"}')
echo "$ALICE" | python3 -m json.tool
ALICE_ID=$(echo "$ALICE" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")

echo "--- Creating Bob ---"
BOB=$(curl -s -X POST $BASE/users -H "Content-Type: application/json" -d '{"name":"Bob","profile_pic_url":"http://pic.com/bob.jpg"}')
echo "$BOB" | python3 -m json.tool
BOB_ID=$(echo "$BOB" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")

echo "--- Creating Charlie ---"
CHARLIE=$(curl -s -X POST $BASE/users -H "Content-Type: application/json" -d '{"name":"Charlie","profile_pic_url":"http://pic.com/charlie.jpg"}')
echo "$CHARLIE" | python3 -m json.tool
CHARLIE_ID=$(echo "$CHARLIE" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")

echo ""
echo "=== 2. LIST ALL USERS ==="
curl -s $BASE/users | python3 -m json.tool

echo ""
echo "=== 3. GET SINGLE USER ==="
curl -s $BASE/users/$ALICE_ID | python3 -m json.tool

echo ""
echo "=== 4. GET NON-EXISTENT USER (error) ==="
curl -s $BASE/users/nonexistent123 | python3 -m json.tool

echo ""
echo "=== 5. CONNECT USERS ==="
echo "--- Connect Alice <-> Bob ---"
curl -s -X POST $BASE/connections -H "Content-Type: application/json" -d "{\"user_id_1\":\"$ALICE_ID\",\"user_id_2\":\"$BOB_ID\"}" | python3 -m json.tool

echo "--- Connect Alice <-> Charlie ---"
curl -s -X POST $BASE/connections -H "Content-Type: application/json" -d "{\"user_id_1\":\"$ALICE_ID\",\"user_id_2\":\"$CHARLIE_ID\"}" | python3 -m json.tool

echo "--- Connect Bob <-> Charlie ---"
curl -s -X POST $BASE/connections -H "Content-Type: application/json" -d "{\"user_id_1\":\"$BOB_ID\",\"user_id_2\":\"$CHARLIE_ID\"}" | python3 -m json.tool

echo ""
echo "=== 6. GET CONNECTIONS ==="
echo "--- Alice's connections ---"
curl -s $BASE/users/$ALICE_ID/connections | python3 -m json.tool

echo ""
echo "=== 7. CONNECTION ERROR CASES ==="
echo "--- Missing fields ---"
curl -s -X POST $BASE/connections -H "Content-Type: application/json" -d '{"user_id_1":""}' | python3 -m json.tool

echo "--- Non-existent user ---"
curl -s -X POST $BASE/connections -H "Content-Type: application/json" -d '{"user_id_1":"fake","user_id_2":"fake2"}' | python3 -m json.tool

echo ""
echo "=== 8. CREATE POSTS ==="
echo "--- Bob posts ---"
POST1=$(curl -s -X POST $BASE/posts -H "Content-Type: application/json" -d "{\"author_id\":\"$BOB_ID\",\"text\":\"Hello from Bob! My first post.\",\"image_url\":\"http://img.com/1.jpg\"}")
echo "$POST1" | python3 -m json.tool
POST1_ID=$(echo "$POST1" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
sleep 0.1

echo "--- Charlie posts ---"
POST2=$(curl -s -X POST $BASE/posts -H "Content-Type: application/json" -d "{\"author_id\":\"$CHARLIE_ID\",\"text\":\"Charlie here, great day!\"}")
echo "$POST2" | python3 -m json.tool
POST2_ID=$(echo "$POST2" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
sleep 0.1

echo "--- Alice posts ---"
POST3=$(curl -s -X POST $BASE/posts -H "Content-Type: application/json" -d "{\"author_id\":\"$ALICE_ID\",\"text\":\"Alice checking in!\"}")
echo "$POST3" | python3 -m json.tool
POST3_ID=$(echo "$POST3" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
sleep 0.1

echo ""
echo "=== 9. LIKE POSTS ==="
echo "--- Alice likes Bob's post ---"
curl -s -X POST $BASE/posts/$POST1_ID/like -H "Content-Type: application/json" -d "{\"user_id\":\"$ALICE_ID\"}" | python3 -m json.tool

echo "--- Charlie likes Bob's post ---"
curl -s -X POST $BASE/posts/$POST1_ID/like -H "Content-Type: application/json" -d "{\"user_id\":\"$CHARLIE_ID\"}" | python3 -m json.tool

echo "--- Alice likes Charlie's post ---"
curl -s -X POST $BASE/posts/$POST2_ID/like -H "Content-Type: application/json" -d "{\"user_id\":\"$ALICE_ID\"}" | python3 -m json.tool

echo ""
echo "=== 10. COMMENT ON POSTS ==="
echo "--- Alice comments on Bob's post ---"
curl -s -X POST $BASE/posts/$POST1_ID/comments -H "Content-Type: application/json" -d "{\"user_id\":\"$ALICE_ID\",\"text\":\"Great post Bob!\"}" | python3 -m json.tool

echo "--- Charlie comments on Bob's post ---"
curl -s -X POST $BASE/posts/$POST1_ID/comments -H "Content-Type: application/json" -d "{\"user_id\":\"$CHARLIE_ID\",\"text\":\"I agree!\"}" | python3 -m json.tool

echo ""
echo "=== 11. GET POST DETAIL (with likes & comments) ==="
curl -s "$BASE/posts/$POST1_ID" | python3 -m json.tool

echo ""
echo "=== 12. GET POST DETAIL WITH PAGINATION (likes_size=1, comments_size=1) ==="
curl -s "$BASE/posts/$POST1_ID?likes_page=0&likes_size=1&comments_page=0&comments_size=1" | python3 -m json.tool

echo ""
echo "=== 13. UNLIKE A POST ==="
curl -s -X DELETE $BASE/posts/$POST1_ID/like -H "Content-Type: application/json" -d "{\"user_id\":\"$ALICE_ID\"}" | python3 -m json.tool
echo "--- Verify unlike (likes_count should be 1 now) ---"
curl -s "$BASE/posts/$POST1_ID" | python3 -c "import sys,json; d=json.load(sys.stdin); print(f'  likes_count: {d[\"likes_count\"]}  (expected: 1)')"

echo ""
echo "=== 14. ALICE'S TIMELINE (should see Bob & Charlie's posts + own) ==="
sleep 0.2
curl -s "$BASE/users/$ALICE_ID/timeline?page=0&size=10" | python3 -m json.tool

echo ""
echo "=== 15. BOB'S TIMELINE ==="
curl -s "$BASE/users/$BOB_ID/timeline?page=0&size=10" | python3 -m json.tool

echo ""
echo "=== 16. TIMELINE PAGINATION (page=0, size=1) ==="
curl -s "$BASE/users/$ALICE_ID/timeline?page=0&size=1" | python3 -m json.tool

echo ""
echo "=== 17. TIMELINE PAGE 2 ==="
curl -s "$BASE/users/$ALICE_ID/timeline?page=1&size=1" | python3 -m json.tool

echo ""
echo "=== 18. ERROR CASES ==="
echo "--- Create post with invalid author ---"
curl -s -X POST $BASE/posts -H "Content-Type: application/json" -d '{"author_id":"fake","text":"test"}' | python3 -m json.tool

echo "--- Create post with missing fields ---"
curl -s -X POST $BASE/posts -H "Content-Type: application/json" -d '{"author_id":"","text":""}' | python3 -m json.tool

echo "--- Like non-existent post ---"
curl -s -X POST $BASE/posts/fake/like -H "Content-Type: application/json" -d "{\"user_id\":\"$ALICE_ID\"}" | python3 -m json.tool

echo "--- Like with non-existent user ---"
curl -s -X POST $BASE/posts/$POST1_ID/like -H "Content-Type: application/json" -d '{"user_id":"ghost"}' | python3 -m json.tool

echo "--- Comment with missing text ---"
curl -s -X POST $BASE/posts/$POST1_ID/comments -H "Content-Type: application/json" -d "{\"user_id\":\"$ALICE_ID\",\"text\":\"\"}" | python3 -m json.tool

echo "--- Comment with missing user_id ---"
curl -s -X POST $BASE/posts/$POST1_ID/comments -H "Content-Type: application/json" -d '{"user_id":"","text":"hello"}' | python3 -m json.tool

echo "--- Timeline for non-existent user ---"
curl -s "$BASE/users/fake/timeline" | python3 -m json.tool

echo "--- Get non-existent post ---"
curl -s "$BASE/posts/fake" | python3 -m json.tool

echo "--- Invalid JSON body ---"
curl -s -X POST $BASE/users -H "Content-Type: application/json" -d 'not json' | python3 -m json.tool

echo "--- Create user with empty name ---"
curl -s -X POST $BASE/users -H "Content-Type: application/json" -d '{"name":""}' | python3 -m json.tool

echo ""
echo "========================================="
echo "=== ALL FLOW TESTS COMPLETE ==="
echo "========================================="

