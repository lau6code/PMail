// Symmetric obfuscation layer for password-bearing request bodies.
//
// Patterned after Forgejo's `web_src/js/features/pwdenc.ts` (see
// `forgejo/modules/auth/pwdenc/pwdenc.go` for the matching server side).
// We use **CryptoJS** rather than `window.crypto.subtle` so the front-end
// still encrypts on hosts that aren't a "secure context" — i.e. self-hosted
// PMail deployments reached over `http://10.x.x.x`, `http://192.168.x.x`,
// `http://mail.example.com` (hosts pointed at 127.0.0.1), or any other
// origin that isn't HTTPS / `http://localhost` / `http://127.0.0.1`.
//
// What this layer buys you:
//
//   - passwords no longer appear verbatim in DevTools network captures,
//     browser extensions that scrape form payloads, or shoulder-surf
//     captures taken on a hostile LAN;
//   - reverse proxies / load balancers that log request bodies in clear
//     text (a recurring ops mistake) stop leaking credentials.
//
// It is **NOT** a substitute for HTTPS: the symmetric key and IV are
// compiled into both the front-end bundle and the back-end binary, so
// anyone who can read the served JS can also recover clear-text. Treat
// the pair as "shared obfuscation material" only. If you want real
// confidentiality on the wire, terminate TLS in front of PMail.

import CryptoJS from 'crypto-js'

// MUST stay in sync with `server/utils/pwdenc/pwdenc.go` Key/IV.
// Rotating either constant requires editing both sides in the same commit;
// `TestCrossImplWireFormat` in `pwdenc_test.go` will fail loudly otherwise.
const KEY = CryptoJS.enc.Utf8.parse('pmail.pwdenc.K01') // 16 ASCII bytes (AES-128)
const IV = CryptoJS.enc.Utf8.parse('pmail.pwdenc.V02') // 16 ASCII bytes (AES-CBC block)

/**
 * Encrypt a clear-text password into the base64 string the back-end
 * expects on `password` / `new_pwd` / `old_password` fields.
 *
 * Output format is exactly `base64(AES-128-CBC-PKCS7(plain))`, with no
 * OpenSSL "Salted__..." envelope. Round-trips through
 * `pwdenc.DecryptIfEncrypted` on the server.
 *
 * @param {string} plain
 * @returns {string} base64 ciphertext, or the original `plain` if empty.
 */
export function encryptPassword(plain) {
  if (plain == null || plain === '') return ''
  const cipher = CryptoJS.AES.encrypt(plain, KEY, {
    iv: IV,
    mode: CryptoJS.mode.CBC,
    padding: CryptoJS.pad.Pkcs7,
  })
  // Skip the OpenSSL "Salted__..." wrapping that CryptoJS produces by
  // default; the back-end wants raw ciphertext bytes.
  return CryptoJS.enc.Base64.stringify(cipher.ciphertext)
}

/**
 * Helper: return a copy of `payload` whose `password` field (when
 * non-empty) has been obfuscated. Returns the original `payload`
 * untouched if `password` is missing or empty, so "reset without
 * password" flows still work.
 *
 * @template {{password?: string}} P
 * @param {P} payload
 * @returns {P}
 */
export function encryptPasswordField(payload) {
  if (!payload || typeof payload.password !== 'string' || payload.password === '') {
    return payload
  }
  return { ...payload, password: encryptPassword(payload.password) }
}