import Fastify, { type FastifyInstance, type FastifyReply, type FastifyRequest } from "fastify";
import { randomUUID } from "node:crypto";
import type { Socket } from "node:net";
import {
  categoryForClientError,
  categoryForFrameworkError,
  INVALID_FIELDS_DETAIL,
  NOT_OBJECT_BODY_ERROR,
  writeProblem,
  writeSocketProblem,
} from "./problem.js";
import { errorLogSerializer, LOG_REDACTION_OPTIONS, requestLogSerializer } from "./logging.js";
import { registerAccountRoutes } from "./accounts.routes.js";
import { registerTicketRoutes } from "./tickets.routes.js";
import type { AccountsService } from "../../services/accounts/accounts.types.js";
import type { TicketsService } from "../../services/tickets/tickets.types.js";

const BODY_LIMIT_BYTES = 64 * 1024;
const HEADERS_TIMEOUT_MILLISECONDS = 10_000;
const REQUEST_TIMEOUT_MILLISECONDS = 30_000;
const KEEP_ALIVE_TIMEOUT_MILLISECONDS = 72_000;
const CONNECTION_CHECK_INTERVAL_MILLISECONDS = 1_000;
const SHUTDOWN_RETRY_AFTER_SECONDS = 1;
const BODY_PARSE_ERROR_CODES: ReadonlySet<string> = new Set([
  "FST_ERR_CTP_INVALID_JSON_BODY",
  "FST_ERR_CTP_EMPTY_JSON_BODY",
]);

type ErrorWithCode = Error & { code?: string };

export type RestServerOptions = {
  trustProxy: string;
  logLevel: string;
  accounts: AccountsService;
  tickets: TicketsService;
};

export type RestServer = {
  app: FastifyInstance;
  beginShutdown: () => void;
};

function answerRequestError(
  error: Error & { statusCode?: number; code?: string },
  request: FastifyRequest,
  reply: FastifyReply,
): void {
  if (error.code !== undefined && BODY_PARSE_ERROR_CODES.has(error.code)) {
    request.log.info({ code: error.code }, "request body refused");
    writeProblem(reply, {
      code: "request_invalid",
      requestId: request.id,
      detail: INVALID_FIELDS_DETAIL,
      errors: [NOT_OBJECT_BODY_ERROR],
    });
    return;
  }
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
  writeProblem(reply, { code, requestId: request.id });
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
    clientErrorHandler: (error: ErrorWithCode, socket: Socket) => {
      const requestId = randomUUID();
      app.log.info({ requestId, err: error }, "connection refused");
      if (!socket.writable) {
        return;
      }
      writeSocketProblem(socket, { code: categoryForClientError(error), requestId });
    },
  });

  app.addHook("onRequest", async (request, reply) => {
    if (!shuttingDown) {
      return;
    }
    reply.header("Connection", "close");
    return writeProblem(reply, {
      code: "shutting_down",
      requestId: request.id,
      retryAfterSeconds: SHUTDOWN_RETRY_AFTER_SECONDS,
    });
  });

  app.setNotFoundHandler((request, reply) => {
    writeProblem(reply, { code: "not_found", requestId: request.id });
  });

  app.setErrorHandler(answerRequestError);

  app.decorateRequest("actor", null);
  registerAccountRoutes(app, options.accounts);
  registerTicketRoutes(app, options.accounts, options.tickets);

  return {
    app,
    beginShutdown: () => {
      shuttingDown = true;
    },
  };
}
