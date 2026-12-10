import { MusicianLayout } from "@/features/musician/components/MusicianLayout";
import { MusicianTitle } from "@/features/musician/components/MusicianTitle";
import { Separator } from "@/components/ui/separator";
import { LoginForm } from "@/components/auth";
import { useMusicianLogin } from "@/features/musician/hooks/use-musician-login";

export function MusicianLoginView() {
  const { handleLogin, accessLoginPending, accessLoginError } =
    useMusicianLogin();

  return (
    <MusicianLayout>
      <MusicianTitle />
      <Separator className={"max-w-4xl"} />

      {accessLoginPending ? (
        <div className="my-4">Signing in...</div>
      ) : (
        <>
          {accessLoginError !== null && (
            <p className="text-destructive mt-4">{accessLoginError}</p>
          )}

          <div className="my-4">
            Please enter the orchestra password to continue.
          </div>

          <LoginForm onLogin={handleLogin} />
        </>
      )}
    </MusicianLayout>
  );
}
