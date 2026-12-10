import { apiGet, apiPost } from "@/lib";
import { ApiError } from "@/errors";
import { API_BASE_URL } from "@/config";

type SessionRole = "musician" | "admin";

export function checkMusicianSession(): Promise<boolean> {
  return checkSession("musician");
}

export function checkAdminSession(): Promise<boolean> {
  return checkSession("admin");
}

export function loginMusician(password: string): Promise<boolean> {
  return login({ role: "musician", password });
}

export function loginAdmin(password: string): Promise<boolean> {
  return login({ role: "admin", password });
}

export function logoutMusician(): Promise<void> {
  return logout({ role: "musician" });
}

export function logoutAdmin(): Promise<void> {
  return logout({ role: "admin" });
}

async function checkSession(role: SessionRole): Promise<boolean> {
  const url = new URL(`${API_BASE_URL}/auth/${role}/session`);

  try {
    await apiGet(url.toString(), {
      response: "ignore",
    });

    return true;
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      if (error.status === 401) {
        return false;
      }

      throw new ApiError(
        `Failed to check ${role} session: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}

type LoginParams = {
  role: SessionRole;
  password: string;
};

async function login({ role, password }: LoginParams): Promise<boolean> {
  const url = new URL(`${API_BASE_URL}/auth/${role}/login`);

  try {
    await apiPost(url.toString(), {
      body: {
        password,
      },
      response: "ignore",
    });

    return true;
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      if (error.status === 401) {
        return false;
      }

      throw new ApiError(
        `Failed to login ${role}: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}

type LogoutParams = {
  role: SessionRole;
};

async function logout({ role }: LogoutParams): Promise<void> {
  const url = new URL(`${API_BASE_URL}/auth/${role}/logout`);

  try {
    await apiPost(url.toString(), {
      response: "ignore",
    });
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw new ApiError(
        `Failed to logout ${role}: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}
