# Authentication: email and password

**Status: proposed design, not implemented yet.** The last two sections list what differs from today's code and the order to build it in.

## Overview

1. A visitor registers with an email and password. We email them a 6-digit code.
2. They enter the code. Only then do we create the account, and they are logged in.
3. Later they log in with email and password.
4. Being logged in means the browser holds a session cookie. The server looks it up on every request, so we can end a session at any time.

### Main decisions

| Decision | Choice | Why |
|---|---|---|
| Login state | Random session token in a cookie, session row in PostgreSQL | Logout, password reset and bans take effect immediately. A 24-hour JWT stays valid until it expires. We have one backend, so JWT's main benefit (checking without a database) gains us little. |
| Unverified signups | Separate `pending_signups` table | `users` contains only people who proved they own their email. Nobody can reserve someone else's address. |
| Password rules | 15 characters minimum, 72 bytes maximum, no forced symbols | Length matters more than symbols. 72 bytes is the bcrypt limit. |
| Error messages | Never reveal whether an email is registered | Stops attackers from collecting a list of our customers. |

## Who can access what

Clients: customer website, admin panel (both browsers) and other services.

| Action | Visitor | Customer | Manager | Admin |
|---|---|---|---|---|
| View the catalog | Yes | Yes | Yes | Yes |
| Place an order | Yes, with contact details | Yes | Yes | Yes |
| View own profile | No | Yes | Yes | Yes |
| View archived products | No | No | Yes | Yes |
| Create, edit, archive products | No | No | Yes | Yes |
| View product analytics | No | No | No | Yes |
| Create managers, change roles | No | No | No | Yes |

- Signup always creates a `customer`. The role is never accepted from the signup request.
- The server checks the role on every request. Hiding a page in the client is not protection.
- A missing session returns `401`; a role without access returns `403`.
- Changing someone's role takes effect on their next request, because the role is read with the session.
- Other services do not use sessions. They need separate credentials, still to be designed.

**Open questions:** who manages orders and contact requests, which contact details guests must give, how managers get accounts, and what other services need to do.

## Endpoints

| Endpoint | Purpose | Logged in? |
|---|---|---|
| `POST /signup` | Start registration, send code | No |
| `POST /verify` | Check code, create account, log in | No |
| `POST /signup/resend` | Send a new code | No |
| `POST /login` | Log in | No |
| `POST /logout` | End this session | Yes |
| `GET /profile` | Current user | Yes |
| `POST /password/forgot` | Email a reset link | No |
| `POST /password/reset` | Set a new password using the link | No |
| `POST /password/change` | Change password | Yes |

## Flow 1: registration

### Part A: the client submits the form

1. **The user** enters email, password and password confirmation.
2. **The client** checks that the passwords match and the password is long enough. This is only for quick feedback. The confirmation is not sent.
3. **The client** sends `POST /signup`:

   ```json
   { "email": "Anton@Example.com", "password": "a long enough password" }
   ```

4. **The server** applies rate limits by IP and by email. Over the limit: `429`.
5. **The server** normalizes the email (trim, lowercase), then validates the email and password. Invalid: `400` with the reason.
6. **The server** hashes the password with bcrypt. It does this even if the email is taken, so response time does not reveal it.
7. **The server** generates a random `signup_id` and checks whether the email is in `users`:
   - **Not registered:** generate a 6-digit code, save a `pending_signups` row (email, password hash, code hash, expiry), and email the code.
   - **Already registered:** save nothing. Email the owner: "You already have an account. Log in or reset your password."
8. **The server** returns the same `202` in both cases:

   ```json
   { "signup_id": "random-value", "message": "Check your email to continue" }
   ```

9. **The client** keeps `signup_id` (for example in `sessionStorage`) and shows the code screen.

No account exists yet and the user is not logged in.

### Part B: the user enters the code

1. **The client** sends `POST /verify`:

   ```json
   { "signup_id": "random-value", "code": "042917" }
   ```

2. **The server** opens a transaction, then finds and locks the `pending_signups` row.
3. **The server** rejects the request if the row is missing, the code has expired, or 5 wrong attempts were already made. All three return the same `400`: "Invalid or expired code".
4. **The server** compares code hashes in constant time. If wrong, it adds 1 to `attempts`, **commits**, and returns that same `400`.
5. If the code is right, in the same transaction **the server**:
   1. creates the `users` row with role `customer` (if the email was registered in the meantime, it stops and returns `409`: "Already registered, please log in");
   2. deletes all pending signups for that email;
   3. creates a session (see [Sessions](#sessions)).
6. **The server** returns `201` and sets the session cookie.
7. **The client** discards `signup_id` and shows the logged-in state.

**Why `signup_id` is needed:** suppose an attacker registers with your email and their own password while you are also registering. If codes were looked up by email alone, your code could activate *their* password. With `signup_id`, a code works only for the signup that requested it.

### Resending the code

1. **The client** sends `POST /signup/resend` with `signup_id`.
2. **The server** allows one resend per 60 seconds and 3 per signup.
3. If the signup exists, it replaces the old code, resets `attempts` and sends the email.
4. It returns `202` even if `signup_id` is unknown.

If the user closes the tab, they simply register again. Old pending rows expire.

## Flow 2: login

1. **The client** sends `POST /login`:

   ```json
   { "email": "anton@example.com", "password": "a long enough password" }
   ```

2. **The server** applies rate limits by IP and by email. Over the limit: `429`.
3. **The server** normalizes and validates the email. It does **not** apply the password length rules here, because a future rule change would lock out existing users. It only rejects empty passwords and those over 72 bytes.
4. **The server** loads the user by email.
5. **The server** compares the password with the stored bcrypt hash. If there is no such user, it compares against a fixed dummy hash so the response takes equally long.
6. On an unknown email or wrong password it returns the same `401`: "Invalid email or password".
7. On success it creates a **new** session, sets the cookie and returns `200`:

   ```json
   { "user": { "id": "…", "email": "anton@example.com", "role": "customer" } }
   ```

8. **The client** stores the user for display. It never sees the session token.

Someone who never entered their code also gets `401`, because they have no account. The login page should say: "Didn't finish registering? Sign up again."

## Flow 3: a request from a logged-in user

1. **The browser** attaches the cookie automatically. The client must use `credentials: "include"` when the API is on another origin.
2. **The middleware** reads the cookie, hashes the token and loads the session with its user.
3. Missing, unknown or expired session: `401`. The client then shows the login page.
4. **The middleware** puts the user ID and role in the request context. Handlers read them only from there, never from the request body.
5. Admin routes also check the role. Logged in but not an admin: `403`.

## Flow 4: logout

1. **The client** sends `POST /logout`.
2. **The server** deletes the session row, clears the cookie and returns `204`.

## Flow 5: forgotten password

1. **The client** sends `POST /password/forgot` with the email.
2. **The server** applies rate limits and always returns `202`: "If this account exists, we sent a link".
3. If the account exists, it stores the hash of a random 32-byte token (valid 30 minutes, single use) and emails a link to the client's reset page. The link's domain comes from config, never from the request.
4. **The user** opens the link and enters a new password. The client sends `POST /password/reset` with the token and password.
5. **The server** validates the password. In one transaction it consumes the token, updates the password hash and deletes **all** of the user's sessions.
6. It returns `204`, emails "Your password was changed", and the client shows the login page.

**Changing a password while logged in** requires the current password. It ends all other sessions and sends the same notification.

## Sessions

- **Token:** 32 bytes from `crypto/rand`, base64url encoded.
- **Storage:** only the SHA-256 hash is saved, so a database leak does not expose usable sessions.
- **Lifetime:** ends after 7 days without use, or 30 days in total. Update `last_used_at` at most once an hour to limit writes.
- **Cookie:** `__Host-session`, with `HttpOnly; Secure; SameSite=Lax; Path=/` and no `Domain`. For local HTTP, config switches to `session` without `Secure`.
- **Never** return the token in JSON or store it in `localStorage`, where injected scripts could read it.
- **CSRF:** reject state-changing requests whose `Origin` is not our frontend. `SameSite=Lax` is a second layer. It also means the production frontend and API must share a site, such as `example.com` and `api.example.com`.

## Security rules

**Codes:** 6 digits from `crypto/rand`, including leading zeros, valid 15 minutes, 5 attempts. Store them as HMAC-SHA-256 with a server secret. Plain SHA-256 is not enough, because all million possible codes can be hashed instantly.

**Passwords:** bcrypt, cost 12 if login stays around 250 ms on the production server. Also reject common and breached passwords at signup and reset.

**Starting rate limits** (adjust with real traffic):

| Action | Per email | Per IP |
|---|---|---|
| Signup | 5 / hour | 20 / hour |
| Login | 10 failures / 15 min | 50 failures / 15 min |
| Verify | 5 attempts per code | 30 / 15 min |
| Forgot password | 3 / hour | 10 / hour |

Use temporary limits, never permanent lockout, or attackers could lock customers out. Count attempts for unknown emails too. Behind a proxy, trust `X-Forwarded-For` only when our own proxy set it.

**Logging:** record signup, login success and failure, logout, and password changes. Never log passwords, codes, tokens or cookies.

**Errors:** return `{ "error": { "code": "invalid_credentials", "message": "…" } }`. Internal error text goes to the log, and the client gets a generic `500`.

## Database changes

```sql
CREATE TABLE pending_signups (
    id_hash         TEXT PRIMARY KEY,          -- SHA-256 of signup_id
    email           TEXT NOT NULL,
    password_hash   TEXT NOT NULL,
    code_hash       TEXT NOT NULL,             -- HMAC-SHA-256
    attempts        INT NOT NULL DEFAULT 0,
    resend_count    INT NOT NULL DEFAULT 0,
    last_sent_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    code_expires_at TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX pending_signups_email_idx ON pending_signups (email);

CREATE TABLE sessions (
    token_hash   TEXT PRIMARY KEY,
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at   TIMESTAMPTZ NOT NULL          -- 30-day limit
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE password_resets (
    token_hash TEXT PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX password_resets_user_id_idx ON password_resets (user_id);
```

A periodic job deletes expired sessions and resets, and pending signups older than 24 hours.

## What differs from today's code

| Today | Target |
|---|---|
| Wrong password or unknown email returns `500` with internal text | `401` with one generic message |
| Invalid signup input returns `500` | `400` |
| Signup returns `409` if the email exists | Same `202` either way |
| `/verify` allows unlimited guesses of a 5-digit code | 5 attempts, 6 digits |
| Code is looked up by email | Looked up by `signup_id` |
| Code stored as plain SHA-256 | HMAC with a server secret |
| No way to get a new code; an expired signup blocks that email | Resend, or register again |
| JWT for 24 hours, also returned in JSON | Revocable session, cookie only |
| Cookie has `Secure: false` hardcoded | Set from config |
| No logout, password reset or rate limits | Added |
| `users.role` defaults to `user`, code uses `customer` | `customer` everywhere |

## Build order

1. **Fix the current flow:** correct status codes, generic login error, `Secure` from config, attempt limit on `/verify`.
2. **Sessions:** table, middleware and logout, then remove JWT. Everyone logs in again once.
3. **New signup flow:** `pending_signups`, `signup_id`, resend. Before removing the `verified` columns, review existing unverified users and decide which to delete.
4. **Rate limits:** Redis fits well. `internal/config/redis.go` exists but is not connected yet.
5. **Password reset and change.**
6. **Extras:** breached-password check, cleanup job, "log out everywhere".

Steps 1 to 5 should be done before real customers use the system. Google login, phone login and two-factor authentication can come later; they would create the same kind of session.

### Tests to write

- Signup and login responses are identical for known and unknown emails.
- The 6th attempt fails even with the correct code.
- A code from one signup does not work with another `signup_id`.
- Two simultaneous `/verify` requests create only one user.
- A session stops working after logout and after a password reset.
- A reset link works only once.
- `Anton@Example.com` and `anton@example.com` are the same account.
