const API_URL =
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
  export default API_URL;

export async function pingBackend() {
  const response = await fetch(`${API_URL}/ping`);

  if (!response.ok) {
    throw new Error("Backend tidak bisa diakses");
  }

  return response.json();
}