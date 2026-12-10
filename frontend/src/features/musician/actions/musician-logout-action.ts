import { logoutMusician, logoutAdmin } from "@/services/auth-service";

export async function musicianLogoutAction() {
  await logoutMusician();
  await logoutAdmin();

  return null;
}