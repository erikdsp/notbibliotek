import { useEffect, useRef, useState, type RefObject } from "react";
import { useLocation, useNavigate } from "react-router";
import type { NavigateFunction } from "react-router";
import { loginMusician } from "@/services/auth-service";

export function useMusicianLogin() {
  const navigate = useNavigate();

  const accessPassword = getAccessPassword(useLocation().hash);

  const accessLoginInProgress = useRef(false);

  const [accessLoginPending, setAccessLoginPending] = useState(
    accessPassword !== null,
  );
  const [accessLoginError, setAccessLoginError] = useState<string | null>(null);

  useEffect(
    function startAccessLogin() {
      if (accessPassword === null || accessLoginInProgress.current) {
        return;
      }

      accessLoginInProgress.current = true;

      void loginWithAccessLink({
        password: accessPassword,
        navigate,
        accessLoginInProgress,
        setAccessLoginError,
        setAccessLoginPending,
      });
    },
    [accessPassword, navigate],
  );

  function handleLogin(password: string): Promise<boolean> {
    return loginAndNavigate({ password, navigate });
  }

  return {
    handleLogin,
    accessLoginPending,
    accessLoginError,
  };
}

// Helpers

function getAccessPassword(hash: string): string | null {
  return new URLSearchParams(hash.replace("#", "")).get("access");
}

type LoginAndNavigateParams = {
  password: string;
  navigate: NavigateFunction;
};

async function loginAndNavigate({
  password,
  navigate,
}: LoginAndNavigateParams): Promise<boolean> {
  const loginSucceeded = await loginMusician(password);

  if (loginSucceeded) {
    await navigate("/", { replace: true });
  }

  return loginSucceeded;
}

type LoginWithAccessLinkParams = {
  password: string;
  navigate: NavigateFunction;
  accessLoginInProgress: RefObject<boolean>;
  setAccessLoginError: (error: string) => void;
  setAccessLoginPending: (pending: boolean) => void;
};

async function loginWithAccessLink({
  password,
  navigate,
  accessLoginInProgress,
  setAccessLoginError,
  setAccessLoginPending,
}: LoginWithAccessLinkParams): Promise<void> {
  try {
    await navigate("/login", { replace: true });

    const loginSucceeded = await loginAndNavigate({
      password,
      navigate,
    });

    if (!loginSucceeded) {
      setAccessLoginError("Invalid access link.");
    }
  } catch {
    setAccessLoginError("Login failed. Please try again.");
  } finally {
    accessLoginInProgress.current = false;
    setAccessLoginPending(false);
  }
}
