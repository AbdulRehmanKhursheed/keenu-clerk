import { clerkMiddleware, createRouteMatcher } from "@clerk/nextjs/server";

const isPublicRoute = createRouteMatcher([
  "/",
  "/sign-in(.*)",
  "/sign-up(.*)",
]);

const isOrgRequiredRoute = createRouteMatcher(["/dashboard(.*)", "/staff(.*)"]);

export default clerkMiddleware(async (auth, req) => {
  if (isPublicRoute(req)) return;

  const { userId, orgId, redirectToSignIn } = await auth();

  if (!userId) return redirectToSignIn();

  // Every merchant page lives under an Organization (a restaurant).
  // If the user has no active org, send them to the org selector.
  if (isOrgRequiredRoute(req) && !orgId) {
    const url = req.nextUrl.clone();
    url.pathname = "/select-restaurant";
    return Response.redirect(url);
  }
});

export const config = {
  matcher: [
    "/((?!_next|[^?]*\\.(?:html?|css|js(?!on)|jpe?g|webp|png|gif|svg|ttf|woff2?|ico|csv|docx?|xlsx?|zip|webmanifest)).*)",
    "/(api|trpc)(.*)",
  ],
};
