const API_URL_FALLBACK = 'http://localhost:8080/api/v1';
const WS_URL_FALLBACK = 'http://localhost:8080';

const resolveHostAwareUrl = (rawUrl: string): string => {
  if (typeof window === 'undefined') {
    return rawUrl;
  }

  try {
    const parsed = new URL(rawUrl);
    const isLocalAlias = parsed.hostname === 'localhost' || parsed.hostname === '127.0.0.1';
    if (!isLocalAlias) {
      return parsed.toString();
    }

    const pageHost = window.location.hostname;
    if (!pageHost || pageHost === 'localhost' || pageHost === '127.0.0.1') {
      return parsed.toString();
    }

    parsed.hostname = pageHost;
    return parsed.toString();
  } catch {
    return rawUrl;
  }
};

export const API_URL = resolveHostAwareUrl(process.env.REACT_APP_API_URL || API_URL_FALLBACK);
export const WS_BASE_URL = resolveHostAwareUrl(process.env.REACT_APP_WS_URL || WS_URL_FALLBACK);
