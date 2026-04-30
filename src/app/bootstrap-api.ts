import { Elysia } from "elysia";
import { BunAdapter } from "elysia/adapter/bun";
import { accommodationRouter } from "@/api/accommodation";
import { allotmentsRouter } from "@/api/allotments";
import { authRouter } from "@/api/auth";
import { billsRouter } from "@/api/bills";
import { eventsRouter } from "@/api/events";
import { financeRouter } from "@/api/finance";
import { healthRouter } from "@/api/health";
import { notificationsRouter } from "@/api/notifications";
import { papersRouter } from "@/api/papers";
import { postersRouter } from "@/api/posters";
import { procurementsRouter } from "@/api/procurements";
import { reviewersRouter } from "@/api/reviewers";
import { statusUpdatesRouter } from "@/api/status-updates";
import { tracksRouter } from "@/api/tracks";
import { usersRouter } from "@/api/users";
import { venuesRouter } from "@/api/venues";
import { createBullBoardPlugin } from "@/plugins/bull-board";

export const createApi = async () => {
  const app = new Elysia({
    prefix: "/api/v1",
    aot: true,
    adapter: BunAdapter,
    precompile: true,
    strictPath: false,
  })
    .use(await createBullBoardPlugin())
    .use(healthRouter)
    .use(authRouter)
    .use(usersRouter)
    .use(venuesRouter)
    .use(accommodationRouter)
    .use(allotmentsRouter)
    .use(eventsRouter)
    .use(financeRouter)
    .use(billsRouter)
    .use(procurementsRouter)
    .use(statusUpdatesRouter)
    .use(notificationsRouter)
    .use(tracksRouter)
    .use(reviewersRouter)
    .use(papersRouter)
    .use(postersRouter);

  return app;
};
