import Fastify, { type FastifyInstance, type FastifyReply, type FastifyRequest } from "fastify";
import { randomUUID } from "node:crypto";
import type { Socket } from "node:net";
import {
  categoryForClientError,
  categoryForFrameworkError,
  writeProblem,
  writeSocketProblem,
} from "./problem.js";
import { errorLogSerializer, LOG_REDACTION_OPTIONS, requestLogSerializer } from "./logging.js";

const BODY_LIMIT_BYTES = 64 * 1024;
const HEADERS_TIMEOUT_MILLISECONDS = 10_000;
const REQUEST_TIMEOUT_MILLISECONDS = 30_000;
const KEEP_ALIVE_TIMEOUT_MILLISECONDS = 72_000;
const CONNECTION_CHECK_INTERVAL_MILLISECONDS = 1_000;
const SHUTDOWN_RETRY_AFTER_SECONDS = 1;

type ClientError = Error & { code?: string };

export type RestServerOptions = {
  trustProxy: string;
  logLevel: string;
};

export type RestServer = {
  app: FastifyInstance;
  beginShutdown: () => void;
};

function answerRequestError(
  error: Error & { statusCode?: number },
  request: FastifyRequest,
  reply: FastifyReply,
): void {
  const code = categoryForFrameworkError(error);
  if (code === "internal_error") {
    request.log.error({ err: error }, "request failed");
  } else {
    request.log.info({ err: error }, "request refused");
  }
  if (reply.sent) {
    reply.raw.destroy();
    return;
  }
  writeProblem(reply, code, request.id);
}

export function buildRestServer(options: RestServerOptions): RestServer {
  let shuttingDown = false;

  const app = Fastify({
    logger: {
      level: options.logLevel,
      serializers: { req: requestLogSerializer, err: errorLogSerializer },
      redact: LOG_REDACTION_OPTIONS,
    },
    bodyLimit: BODY_LIMIT_BYTES,
    requestTimeout: REQUEST_TIMEOUT_MILLISECONDS,
    keepAliveTimeout: KEEP_ALIVE_TIMEOUT_MILLISECONDS,
    http: {
      headersTimeout: HEADERS_TIMEOUT_MILLISECONDS,
      connectionsCheckingInterval: CONNECTION_CHECK_INTERVAL_MILLISECONDS,
    },
    trustProxy: options.trustProxy,
    requestIdHeader: false,
    genReqId: () => randomUUID(),
    return503OnClosing: false,
    frameworkErrors: answerRequestError,
    clientErrorHandler: (error: ClientError, socket: Socket) => {
      const requestId = randomUUID();
      app.log.info({ requestId, err: error }, "connection refused");
      if (!socket.writable) {
        return;
      }
      writeSocketProblem(socket, categoryForClientError(error), requestId);
    },
  });

  app.addHook("onRequest", async (request, reply) => {
    if (!shuttingDown) {
      return;
    }
    reply.header("Connection", "close");
    reply.header("Retry-After", String(SHUTDOWN_RETRY_AFTER_SECONDS));
    return writeProblem(reply, "shutting_down", request.id);
  });

  app.setNotFoundHandler((request, reply) => {
    writeProblem(reply, "not_found", request.id);
  });

  app.setErrorHandler(answerRequestError);

  return {
    app,
    beginShutdown: () => {
      shuttingDown = true;
    },
  };
}
