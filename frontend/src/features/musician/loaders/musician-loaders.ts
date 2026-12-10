import { checkMusicianSession } from "@/services/auth-service";
import { redirect, replace } from "react-router";

export async function requireMusicianSession() {
  const hasValidSession = await checkMusicianSession();

  if (!hasValidSession) {
    return redirect("/login");
  }

  return null;
}

export async function redirectIfMusicianAccessGranted() {
  const hasValidSession = await checkMusicianSession();

  if (hasValidSession) {
    return replace("/");
  }

  return null;
}