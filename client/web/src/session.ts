import { ApiError, authApi, httpClient, usersApi } from "./api";
import type { GuestAuthResponse, Player } from "./api";

export type GuestIdentity = GuestAuthResponse["guest"];
export type SessionIdentity = Player | GuestIdentity;

const GUEST_SESSION_KEY = "tobys_guest_profile";
let activeIdentity: SessionIdentity | null = null;

export function getSession(): SessionIdentity | null {
  return activeIdentity;
}

export function isPlayer(identity: SessionIdentity | null): identity is Player {
  return identity !== null && identity.role !== "guest";
}

export function setPlayerSession(player: Player): void {
  sessionStorage.removeItem(GUEST_SESSION_KEY);
  activeIdentity = player;
}

export function setGuestSession(guest: GuestIdentity): void {
  sessionStorage.setItem(GUEST_SESSION_KEY, JSON.stringify(guest));
  activeIdentity = guest;
}

export function clearSession(): void {
  authApi.logout();
  sessionStorage.removeItem(GUEST_SESSION_KEY);
  activeIdentity = null;
}

export async function restoreSession(): Promise<void> {
  if (!httpClient.getToken()) {
    activeIdentity = null;
    sessionStorage.removeItem(GUEST_SESSION_KEY);
    return;
  }

  const guestValue = sessionStorage.getItem(GUEST_SESSION_KEY);
  if (guestValue) {
    try {
      const guest: unknown = JSON.parse(guestValue);
      if (
        typeof guest === "object" &&
        guest !== null &&
        "role" in guest &&
        guest.role === "guest" &&
        "guest_id" in guest &&
        typeof guest.guest_id === "string" &&
        "nickname" in guest &&
        typeof guest.nickname === "string" &&
        "display_name" in guest &&
        typeof guest.display_name === "string"
      ) {
        activeIdentity = {
          guest_id: guest.guest_id,
          nickname: guest.nickname,
          display_name: guest.display_name,
          role: "guest",
        };
        return;
      }
    } catch {
      sessionStorage.removeItem(GUEST_SESSION_KEY);
    }
  }

  try {
    activeIdentity = await usersApi.getMe();
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      clearSession();
      return;
    }
    throw error;
  }
}
