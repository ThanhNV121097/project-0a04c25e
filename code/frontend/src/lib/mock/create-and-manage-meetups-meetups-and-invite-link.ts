/**
 * Stand-in for what the server does when it creates a meetup: it mints the invite
 * code (12 characters, 32-letter-and-digit alphabet, crypto randomness) and ignores
 * any code the browser sends. Deleted when the API lands.
 */
const ALPHABET = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789";

export function mockInviteCode(): string {
  const bytes = new Uint8Array(12);
  crypto.getRandomValues(bytes);
  return Array.from(bytes, (b) => ALPHABET[b % ALPHABET.length]).join("");
}
