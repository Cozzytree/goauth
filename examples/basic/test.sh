#!/usr/bin/env bash
# ─────────────────────────────────────────────────────────────────────────────
# test.sh — end-to-end test suite for the goauth demo server
#
# Prerequisites:
#   docker compose up -d   (postgres)
#   go run .               (server on :8080)
#   jq                     (brew install jq / apt install jq)
#
# Usage:
#   chmod +x test.sh
#   ./test.sh
# ─────────────────────────────────────────────────────────────────────────────
set -euo pipefail

BASE="${BASE_URL:-http://localhost:8080}"
COOKIE_JAR="$(mktemp)"
COOKIE_JAR2="$(mktemp)"   # second jar for a parallel session
trap 'rm -f "$COOKIE_JAR" "$COOKIE_JAR2"' EXIT

# ── colours ───────────────────────────────────────────────────────────────────
GREEN='\033[0;32m'
RED='\033[0;31m'
CYAN='\033[0;36m'
BOLD='\033[1m'
RESET='\033[0m'

PASS=0
FAIL=0

pass() { echo -e "  ${GREEN}✓${RESET} $1"; ((PASS++)) || true; }
fail() { echo -e "  ${RED}✗${RESET} $1"; ((FAIL++)) || true; }

section() {
  echo
  echo -e "${CYAN}${BOLD}━━━  $1  ━━━${RESET}"
}

# ── HTTP helpers ──────────────────────────────────────────────────────────────
# All helpers print the response and return it as a string.

POST() {   # POST <path> <json-body> [cookie-jar]
  local jar="${3:-$COOKIE_JAR}"
  curl -s -c "$jar" -b "$jar" \
       -H "Content-Type: application/json" \
       -d "$2" "$BASE$1"
}

GET() {    # GET <path> [cookie-jar]
  local jar="${2:-$COOKIE_JAR}"
  curl -s -c "$jar" -b "$jar" "$BASE$1"
}

PATCH() {  # PATCH <path> <json-body>
  curl -s -c "$COOKIE_JAR" -b "$COOKIE_JAR" \
       -X PATCH \
       -H "Content-Type: application/json" \
       -d "$2" "$BASE$1"
}

DELETE_REQ() {  # DELETE <path> <json-body>
  curl -s -c "$COOKIE_JAR" -b "$COOKIE_JAR" \
       -X DELETE \
       -H "Content-Type: application/json" \
       -d "$2" "$BASE$1"
}

# Pull the most recently "sent" email from the dev mailbox.
last_email() { GET "/dev/last-email"; }
last_token() { GET "/dev/last-email" | jq -r '.token // empty'; }

# ── assertion helpers ─────────────────────────────────────────────────────────
has_key()  { echo "$1" | jq -e "$2" > /dev/null 2>&1; }
jq_val()   { echo "$1" | jq -r "$2"; }

assert_key() {           # assert_key <res> <jq-expr> <label>
  if has_key "$1" "$2"; then pass "$3"
  else fail "$3 (got: $1)"; fi
}

assert_val() {           # assert_val <res> <jq-expr> <expected> <label>
  local got; got=$(jq_val "$1" "$2")
  if [[ "$got" == "$3" ]]; then pass "$4"
  else fail "$4 (expected '$3', got '$got')"; fi
}

assert_no_error() {      # assert_no_error <res> <label>
  if ! has_key "$1" '.error'; then pass "$2"
  else fail "$2 — unexpected error: $(jq_val "$1" '.error')"; fi
}

assert_error() {         # assert_error <res> <label>
  if has_key "$1" '.error'; then pass "$2"
  else fail "$2 (expected an error, got: $1)"; fi
}

# ─────────────────────────────────────────────────────────────────────────────
# Wait for the server to be ready.
# ─────────────────────────────────────────────────────────────────────────────
echo -e "${BOLD}Waiting for server at $BASE …${RESET}"
for i in $(seq 1 20); do
  if curl -s "$BASE/auth/session" > /dev/null 2>&1; then
    echo -e "${GREEN}Server is up.${RESET}"
    break
  fi
  sleep 0.5
  if [[ $i -eq 20 ]]; then
    echo -e "${RED}Server did not start in time. Is 'go run .' running?${RESET}"
    exit 1
  fi
done

# ─────────────────────────────────────────────────────────────────────────────
# 1. SIGN UP
# ─────────────────────────────────────────────────────────────────────────────
section "1 · Sign Up"
RES=$(POST "/auth/sign-up/email" \
  '{"email":"demo@example.com","password":"Password1!","name":"Demo User"}')
echo "$RES" | jq .
assert_key "$RES" '.user'                           "user returned"
assert_key "$RES" '.session'                        "session returned"
assert_val "$RES" '.user.email'    "demo@example.com" "correct email"
assert_val "$RES" '.user.name'     "Demo User"       "correct name"
assert_val "$RES" '.user.emailVerified' "false"      "email not yet verified"

# Extract session token for later assertions.
SESSION_TOKEN=$(jq_val "$RES" '.session.token')

# ─────────────────────────────────────────────────────────────────────────────
# 2. GET SESSION (using cookie)
# ─────────────────────────────────────────────────────────────────────────────
section "2 · Get Session"
RES=$(GET "/auth/session")
echo "$RES" | jq .
assert_key "$RES" '.user'                           "session has user"
assert_key "$RES" '.session'                        "session object present"
assert_val "$RES" '.user.email' "demo@example.com"  "session email matches"

# ─────────────────────────────────────────────────────────────────────────────
# 3. PROTECTED ROUTE /me
# ─────────────────────────────────────────────────────────────────────────────
section "3 · Protected Route /me"
RES=$(GET "/me")
echo "$RES" | jq .
assert_key "$RES" '.user'                           "/me returns user"
assert_val "$RES" '.user.email' "demo@example.com"  "correct user on /me"

# Access /me without a session — should be 401.
RES_ANON=$(curl -s "$BASE/me")
assert_error "$RES_ANON"                            "unauthenticated request rejected"

# ─────────────────────────────────────────────────────────────────────────────
# 4. SIGN OUT
# ─────────────────────────────────────────────────────────────────────────────
section "4 · Sign Out"
RES=$(POST "/auth/sign-out" '{}')
echo "$RES" | jq .
assert_key "$RES" '.message'                        "sign-out message returned"

RES=$(GET "/auth/session")
assert_error "$RES"                                 "session gone after sign-out"

# ─────────────────────────────────────────────────────────────────────────────
# 5. SIGN IN
# ─────────────────────────────────────────────────────────────────────────────
section "5 · Sign In"
RES=$(POST "/auth/sign-in/email" \
  '{"email":"demo@example.com","password":"Password1!"}')
echo "$RES" | jq .
assert_key "$RES" '.user'                           "user returned on sign-in"
assert_key "$RES" '.session'                        "session returned on sign-in"

# Wrong password — should fail.
RES=$(POST "/auth/sign-in/email" \
  '{"email":"demo@example.com","password":"wrongpassword"}')
assert_error "$RES"                                 "wrong password rejected"

# ─────────────────────────────────────────────────────────────────────────────
# 6. CHANGE PASSWORD (with session revocation)
# ─────────────────────────────────────────────────────────────────────────────
section "6 · Change Password"
RES=$(POST "/auth/change-password" \
  '{"currentPassword":"Password1!","newPassword":"NewPass99!","revokeOtherSessions":false}')
echo "$RES" | jq .
assert_key "$RES" '.message'                        "change-password success"

# Old password should no longer work.
RES=$(POST "/auth/sign-in/email" \
  '{"email":"demo@example.com","password":"Password1!"}')
assert_error "$RES"                                 "old password rejected"

# New password works.
RES=$(POST "/auth/sign-in/email" \
  '{"email":"demo@example.com","password":"NewPass99!"}')
assert_no_error "$RES"                              "sign-in with new password"

# ─────────────────────────────────────────────────────────────────────────────
# 7. FORGOT PASSWORD + RESET PASSWORD
# ─────────────────────────────────────────────────────────────────────────────
section "7 · Forgot Password → Reset Password"

# Trigger password reset (always 200, even for unknown emails).
RES=$(POST "/auth/forgot-password" '{"email":"demo@example.com"}')
echo "$RES" | jq .
assert_key "$RES" '.message'                        "forgot-password accepted"

# Grab the reset token from the dev mailbox.
sleep 0.2
RESET_TOKEN=$(last_token)
if [[ -z "$RESET_TOKEN" ]]; then
  fail "no reset token in mailbox"
else
  pass "reset token received: ${RESET_TOKEN:0:12}…"
fi

# Reset the password.
RES=$(POST "/auth/reset-password" \
  "{\"token\":\"$RESET_TOKEN\",\"newPassword\":\"Reset123!\"}")
echo "$RES" | jq .
assert_key "$RES" '.message'                        "reset-password success"

# Sign in with reset password.
RES=$(POST "/auth/sign-in/email" \
  '{"email":"demo@example.com","password":"Reset123!"}')
assert_no_error "$RES"                              "sign-in after password reset"

# Reusing the same token should fail.
RES=$(POST "/auth/reset-password" \
  "{\"token\":\"$RESET_TOKEN\",\"newPassword\":\"Other456!\"}")
assert_error "$RES"                                 "reset token single-use enforced"

# ─────────────────────────────────────────────────────────────────────────────
# 8. EMAIL VERIFICATION
# ─────────────────────────────────────────────────────────────────────────────
section "8 · Email Verification"

# A verification email was sent automatically at sign-up (SendOnSignUp: true).
# Fetch the latest token from the mailbox.
VERIFY_TOKEN=$(GET "/dev/emails" | jq -r '[.[] | select(.type=="verify-email")] | last | .token // empty')
if [[ -z "$VERIFY_TOKEN" ]]; then
  # Resend manually.
  RES=$(POST "/auth/send-verification-email" '{"email":"demo@example.com"}')
  echo "$RES" | jq .
  assert_key "$RES" '.message'                      "resend verification accepted"
  sleep 0.2
  VERIFY_TOKEN=$(last_token)
fi

if [[ -z "$VERIFY_TOKEN" ]]; then
  fail "no verification token available"
else
  pass "verification token received: ${VERIFY_TOKEN:0:12}…"
fi

# Click the verification link.
RES=$(GET "/auth/verify-email?token=$VERIFY_TOKEN")
echo "$RES" | jq .
assert_key "$RES" '.message'                        "verify-email success"
assert_key "$RES" '.user'                           "user returned after verification"
assert_key "$RES" '.session'                        "session auto-created (AutoSignInAfterVerification)"

# Session is now active — check emailVerified.
RES=$(GET "/auth/session")
assert_val "$RES" '.user.emailVerified' "true"      "emailVerified is now true"

# Using the same token again should fail.
RES=$(GET "/auth/verify-email?token=$VERIFY_TOKEN")
assert_error "$RES"                                 "verification token single-use enforced"

# ─────────────────────────────────────────────────────────────────────────────
# 9. UPDATE USER
# ─────────────────────────────────────────────────────────────────────────────
section "9 · Update User"
RES=$(PATCH "/auth/update-user" \
  '{"name":"Updated Name","image":"https://example.com/avatar.png"}')
echo "$RES" | jq .
assert_key "$RES" '.user'                           "update-user returns user"
assert_val "$RES" '.user.name'  "Updated Name"      "name updated"
assert_val "$RES" '.user.image' "https://example.com/avatar.png" "image updated"

# Partial update (name only).
RES=$(PATCH "/auth/update-user" '{"name":"Partial Update"}')
assert_val "$RES" '.user.name'  "Partial Update"    "partial update (name) works"

# ─────────────────────────────────────────────────────────────────────────────
# 10. CHANGE EMAIL
# ─────────────────────────────────────────────────────────────────────────────
section "10 · Change Email"

# Request the email change — sends a verification link to the new address.
RES=$(POST "/auth/change-email" '{"newEmail":"new@example.com"}')
echo "$RES" | jq .
assert_key "$RES" '.message'                        "change-email request accepted"

# Grab the confirmation token sent to new@example.com.
sleep 0.2
CHANGE_EMAIL_TOKEN=$(GET "/dev/emails" | \
  jq -r '[.[] | select(.type=="change-email")] | last | .token // empty')
if [[ -z "$CHANGE_EMAIL_TOKEN" ]]; then
  fail "no change-email token in mailbox"
else
  pass "change-email token received: ${CHANGE_EMAIL_TOKEN:0:12}…"
fi

# Confirm the change.
RES=$(GET "/auth/verify-email-change?token=$CHANGE_EMAIL_TOKEN")
echo "$RES" | jq .
assert_key "$RES" '.message'                        "verify-email-change success"

# Session should now show the new email.
RES=$(GET "/auth/session")
assert_val "$RES" '.user.email' "new@example.com"   "email updated in session"
assert_val "$RES" '.user.emailVerified' "false"     "new email requires re-verification"

# Sign in with the old email should now fail.
RES=$(POST "/auth/sign-in/email" \
  '{"email":"demo@example.com","password":"Reset123!"}')
assert_error "$RES"                                 "old email no longer works"

# Sign in with new email works.
RES=$(POST "/auth/sign-in/email" \
  '{"email":"new@example.com","password":"Reset123!"}')
assert_no_error "$RES"                              "sign-in with new email"

# ─────────────────────────────────────────────────────────────────────────────
# 11. MULTIPLE SESSIONS (revokeOtherSessions)
# ─────────────────────────────────────────────────────────────────────────────
section "11 · Multiple Sessions"

# Sign in from a second "browser" (separate cookie jar).
RES2=$(POST "/auth/sign-in/email" \
  '{"email":"new@example.com","password":"Reset123!"}' "$COOKIE_JAR2")
assert_no_error "$RES2"                             "second session created"

# Both sessions are valid.
RES=$(GET "/auth/session" "$COOKIE_JAR")
assert_key "$RES" '.user'                           "first session still valid"
RES=$(GET "/auth/session" "$COOKIE_JAR2")
assert_key "$RES" '.user'                           "second session valid"

# Change password with revokeOtherSessions=true from the first session.
RES=$(POST "/auth/change-password" \
  '{"currentPassword":"Reset123!","newPassword":"Final789!","revokeOtherSessions":true}' \
  "$COOKIE_JAR")
assert_key "$RES" '.message'                        "change-password with revoke"

# Second session should now be invalidated.
RES=$(GET "/auth/session" "$COOKIE_JAR2")
assert_error "$RES"                                 "second session revoked"

# ─────────────────────────────────────────────────────────────────────────────
# 12. DELETE ACCOUNT
# ─────────────────────────────────────────────────────────────────────────────
section "12 · Delete Account"

# Sign in with final password.
RES=$(POST "/auth/sign-in/email" \
  '{"email":"new@example.com","password":"Final789!"}')
assert_no_error "$RES"                              "sign-in before delete"

# Delete with wrong password — should fail.
RES=$(POST "/auth/delete-account" '{"password":"wrongpassword"}')
assert_error "$RES"                                 "delete rejected with wrong password"

# Delete with correct password.
RES=$(POST "/auth/delete-account" '{"password":"Final789!"}')
echo "$RES" | jq .
assert_key "$RES" '.message'                        "delete-account success"

# Session is gone.
RES=$(GET "/auth/session")
assert_error "$RES"                                 "session invalidated after delete"

# Sign in with deleted account — should fail.
RES=$(POST "/auth/sign-in/email" \
  '{"email":"new@example.com","password":"Final789!"}')
assert_error "$RES"                                 "deleted account cannot sign in"

# ─────────────────────────────────────────────────────────────────────────────
# SUMMARY
# ─────────────────────────────────────────────────────────────────────────────
echo
echo -e "${BOLD}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"
echo -e "  ${GREEN}${BOLD}PASS${RESET}  $PASS"
echo -e "  ${RED}${BOLD}FAIL${RESET}  $FAIL"
echo -e "${BOLD}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"

if [[ $FAIL -gt 0 ]]; then
  exit 1
fi
