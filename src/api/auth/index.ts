import { Elysia } from "elysia";
import {
  changePasswordHandler,
  forgotPasswordHandler,
  listRolesHandler,
  loginHandler,
  logoutHandler,
  meHandler,
  refreshHandler,
  resetPasswordHandler,
  updateMeHandler,
} from "@/api/auth/handler";
import {
  changePasswordRequestValidator,
  forgotPasswordRequestValidator,
  listRolesQuerySchema,
  loginRequestValidator,
  logoutRequestValidator,
  refreshRequestValidator,
  resetPasswordRequestValidator,
  updateMeRequestValidator,
} from "@/api/auth/models";

const router = new Elysia({
  prefix: "/auth",
});

router.post("/login", loginHandler, {
  body: loginRequestValidator,
});

router.post("/logout", logoutHandler, {
  body: logoutRequestValidator,
});

router.post("/refresh", refreshHandler, {
  body: refreshRequestValidator,
});

router.post("/forgot-password", forgotPasswordHandler, {
  body: forgotPasswordRequestValidator,
});

router.post("/reset-password", resetPasswordHandler, {
  body: resetPasswordRequestValidator,
});

router.post("/change-password", changePasswordHandler, {
  body: changePasswordRequestValidator,
});

router.get("/roles", listRolesHandler, {
  query: listRolesQuerySchema,
});

router.get("/me", meHandler);

router.patch("/me", updateMeHandler, {
  body: updateMeRequestValidator,
});

export { router as authRouter };
