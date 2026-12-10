import { useNavigate } from "react-router";
import { loginAdmin } from "@/services/auth-service";
import { AdminLayout } from "@/features/admin/components/shared/AdminLayout";
import { AdminTitle } from "@/features/admin/components/shared/AdminTitle";
import { Separator } from "@/components/ui/separator";
import { LoginForm } from "@/components/auth";

export function AdminLoginView() {
   const navigate = useNavigate();

  async function handleLogin(password: string): Promise<boolean> {
    const loginSucceeded = await loginAdmin(password);

    if (loginSucceeded) {
      await navigate("/admin", { replace: true });
    }

    return loginSucceeded;
  }

   return (
    <AdminLayout>
      <AdminTitle />
      <Separator />
      <LoginForm onLogin={handleLogin} />

    </AdminLayout>
  );
}
