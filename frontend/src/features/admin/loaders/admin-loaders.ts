import { checkAdminSession } from "@/services/auth-service";
import { redirect } from "react-router";

export async function requireAdminSession() {
  const hasValidSession = await checkAdminSession();

  if (!hasValidSession) {
    return redirect("/admin/login");
  }

  return null;
}

export async function redirectIfAdminAccessGranted() {
  const hasValidSession = await checkAdminSession();

  if (hasValidSession) {
    return redirect("/admin");
  }

  return null;
}