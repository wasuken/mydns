#!/bin/bash

PASS=0
FAIL=0

check() {
    local desc=$1
    local expected=$2
    local actual=$3
    if echo "$actual" | grep -q "$expected"; then
        echo "PASS: $desc"
        PASS=$((PASS + 1))
    else
        echo "FAIL: $desc"
        echo "  expected: $expected"
        echo "  actual:   $actual"
        FAIL=$((FAIL + 1))
    fi
}

check "A"     "192.168.1.1"        "$(dig @localhost -p 5053 example.com A +short)"
check "AAAA"  "::1"                "$(dig @localhost -p 5053 example.com AAAA +short)"
check "CNAME" "example.com."       "$(dig @localhost -p 5053 www.example.com CNAME +short)"
check "MX"    "mail.example.com."  "$(dig @localhost -p 5053 example.com MX +short)"
check "NS"    "ns1.example.com."   "$(dig @localhost -p 5053 example.com NS +short)"
check "TXT"   "v=spf1"             "$(dig @localhost -p 5053 example.com TXT +short)"
check "SOA"   "ns1.example.com."   "$(dig @localhost -p 5053 example.com SOA +short)"

echo ""
echo "PASS: $PASS / FAIL: $FAIL"
