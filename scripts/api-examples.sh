#!/bin/bash

BASE_URL="http://localhost:8080/api/v1"

echo "=== API Examples ==="

echo -e "\n1. Health Check"
curl -s "$BASE_URL/health" | jq .

echo -e "\n2. Get all customers"
curl -s "$BASE_URL/customers" | jq .

echo -e "\n3. Create a customer"
curl -s -X POST "$BASE_URL/customers" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试公司",
    "tier": "premium",
    "contract_value": 1500000
  }' | jq .

echo -e "\n4. Get all roadmap items"
curl -s "$BASE_URL/roadmap-items" | jq .

echo -e "\n5. Get all commitments"
curl -s "$BASE_URL/commitments" | jq .

echo -e "\n6. Get commitment detail"
curl -s "$BASE_URL/commitments/1/detail" | jq .

echo -e "\n7. Calculate risk score for commitment 1"
curl -s -X POST "$BASE_URL/risk-scores/calculate" \
  -H "Content-Type: application/json" \
  -d '{"commitment_id": 1}' | jq .

echo -e "\n8. Get risk leaderboard"
curl -s "$BASE_URL/risk-scores/leaderboard?limit=5" | jq .

echo -e "\n9. Get all score rules"
curl -s "$BASE_URL/score-rules" | jq .

echo -e "\n10. Get active score rules"
curl -s "$BASE_URL/score-rules/active" | jq .

echo -e "\n=== API Examples Completed ==="
