export const normalizeAuthToken = (rawToken: string | null | undefined): string | null => {
  if (!rawToken) {
    return null;
  }

  let token = String(rawToken).trim();
  if (!token) {
    return null;
  }

  if (token.toLowerCase().startsWith('bearer ')) {
    token = token.slice(7).trim();
  }

  if (token.length >= 2 && token.startsWith('"') && token.endsWith('"')) {
    token = token.slice(1, -1).trim();
  }

  return token || null;
};