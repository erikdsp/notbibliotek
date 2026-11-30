export type CustomizationConfig = {
  orchestraName: string;
};

export async function fetchCustomizationConfig(): Promise<CustomizationConfig | null> {
  const response = await fetch("/customization/config.json");

  if (response.status === 404) {
    return null;
  }

  if (!response.ok) {
    throw new Error("Failed to load customization config");
  }

  return response.json();
}
