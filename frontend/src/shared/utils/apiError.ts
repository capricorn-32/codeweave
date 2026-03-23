export const getApiErrorMessage = (error: any, fallback: string): string => {
  return error?.response?.data?.error || fallback;
};
