/**
 * The one place the sign-up and sign-in pages reach the server. While the
 * design runs on mock data it re-exports the mock; the backend story swaps
 * these two lines for fetches to /v1/auth/sign-up and /v1/auth/sign-in.
 */
export { mockSignUp as signUpRequest, mockSignIn as signInRequest } from "./mock/sign-up-and-sign-in-accounts-and-roles";
export type { AuthFailure, AuthResult } from "./mock/sign-up-and-sign-in-accounts-and-roles";

/** The longest a person may type, as the server refuses it. */
export const AUTH_LIMITS = { name: 80, email: 120, password: 72 } as const;
