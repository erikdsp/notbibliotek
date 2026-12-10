import { Link, useNavigate } from "react-router";
import { loginMusician } from "@/services/auth-service";
import { MusicianLayout } from "@/features/musician/components/MusicianLayout";
import { MusicianTitle } from "@/features/musician/components/MusicianTitle";
import { Separator } from "@/components/ui/separator";
import { LoginForm } from "@/components/auth";

export function MusicianLoginView() {
  const navigate = useNavigate();

  async function handleLogin(password: string): Promise<boolean> {
    const loginSucceeded = await loginMusician(password);

    if (loginSucceeded) {
      await navigate("/", { replace: true });
    }

    return loginSucceeded;
  }

  return (
    <MusicianLayout>
      <MusicianTitle />
      <Separator className={"max-w-4xl"} />
      <div className="my-4">
        Welcome! Please enter the orchestra password to continue.
      </div>
      <LoginForm onLogin={handleLogin} />
      <div className="w-full max-w-4xl flex flex-col items-center gap-4 mt-auto pb-4">
        <Separator />

        <Link
          to="/admin"
          className="text-sm text-muted-foreground hover:text-foreground"
        >
          Admin login
        </Link>
      </div>
    </MusicianLayout>
  );
}
