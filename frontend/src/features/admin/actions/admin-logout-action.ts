import { logoutAdmin } from "@/services/auth-service";

export async function adminLogoutAction() {
  await logoutAdmin();
  return null;
}
