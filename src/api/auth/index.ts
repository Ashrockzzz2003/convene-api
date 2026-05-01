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

const router = new Elysia({
  prefix: "/auth",
});

router.post("/login", loginHandler);

router.post("/logout", logoutHandler);

router.post("/refresh", refreshHandler);

router.post("/forgot-password", forgotPasswordHandler);

router.post("/reset-password", resetPasswordHandler);

router.post("/change-password", changePasswordHandler);

router.get("/roles", listRolesHandler);

router.get("/me", meHandler);

router.patch("/me", updateMeHandler);

export { router as authRouter };
