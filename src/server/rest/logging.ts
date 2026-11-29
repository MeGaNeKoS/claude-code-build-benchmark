const LOG_TEXT_LIMIT_CHARACTERS = 512;
const REDACTED_VALUE = "[redacted]";

export const LOG_REDACTION_OPTIONS = {
  paths: ["req.headers.authorization", "*.password", "password"],
  censor: REDACTED_VALUE,
};

export function limitLogText(text: string): string {
  return text.slice(0, LOG_TEXT_LIMIT_CHARACTERS);
}

export function requestLogSerializer(request: { method?: string; url?: string }): {
  method: string | undefined;
  url: string;
} {
  return { method: request.method, url: limitLogText(request.url ?? "") };
}

export function errorLogSerializer(error: Error & { code?: string }): {
  type: string;
  code: string | undefined;
  message: string;
  stack: string;
} {
  return {
    type: error.name,
    code: error.code,
    message: limitLogText(error.message),
    stack: limitLogText(error.stack ?? ""),
  };
}
