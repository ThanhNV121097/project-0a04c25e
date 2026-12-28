/** "Answered" and "waiting" count against whichever is larger: people invited or answers in. */
export function invitedCount(invited: number, responses: number): number {
  return Math.max(invited, responses);
}
