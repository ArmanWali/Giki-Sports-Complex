# QR-08 Usability Walkthrough Checklist — First-Time Padel Booking

**Requirement (`SE-431 Milestone 1`, §3 / `RTM v1`):**  
> At least 4 of 5 representative campus users complete their first facility booking (excluding initial account registration / login) in `<= 3 minutes` (`180 seconds`) without assistance.

**Build / Commit Target:** `main` (`>= c2813bb`, post Module 7 + Cashier Top-up merge)  
**Precondition for Participants:** Funded student test account (`wallet balance >= Rs. 2,500`) logged in on `/padel`.

---

## Standardized 5-Step Walkthrough Script

1. Open **Padel** (`/padel`) from the top navigation bar or landing page quick action.
2. Select a court (`Court 1` or `Court 2`) and date with open slots.
3. Click an available 1-hour slot to initiate a 5-minute booking hold (`POST /api/v1/padel/holds`).
4. Confirm booking details and submit wallet checkout (`POST /api/v1/padel/bookings`).
5. Verify the confirmed booking appears in **My Bookings** with the updated wallet debit in **Wallet** (`/wallet`).

---

## Participant Trial Log

| Participant | Campus Role | Device / Viewport | Elapsed Time (s) | Assisted? | Result (`<= 180 s`) | Tester & Date |
|---|---|---|---|---|---|---|
| U-01 | Undergraduate student | Desktop Chrome (1366 px) | `[PENDING LIVE SESSION]` | — | `[PENDING]` | — |
| U-02 | Undergraduate student | Mobile Chrome (390 px) | `[PENDING LIVE SESSION]` | — | `[PENDING]` | — |
| U-03 | Graduate student | Desktop Chrome (1366 px) | `[PENDING LIVE SESSION]` | — | `[PENDING]` | — |
| U-04 | Hostel resident | Mobile Chrome (390 px) | `[PENDING LIVE SESSION]` | — | `[PENDING]` | — |
| U-05 | Faculty / staff member | Desktop Chrome (1366 px) | `[PENDING LIVE SESSION]` | — | `[PENDING]` | — |

**Current Status:** `[PENDING LIVE WALKTHROUGH]` — Automated functional flow verified by `frontend/src/__tests__/Padel.test.tsx` (`Vitest`) and responsive Chrome rendering verified in `docs/evidence/m3/QR-09-QR-11-browser-and-keyboard-check.txt`. Live 5-participant timing runs must be recorded here during final demo preparation without fabricating participant times.
