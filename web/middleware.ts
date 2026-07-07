import { NextResponse, type NextRequest } from "next/server";

// Coarse, edge-level check: does a refresh_token cookie exist at all. This
// only prevents an obvious flash of the wrong page — it never validates the
// token itself (that happens client-side in AuthProvider/AuthGuard, and
// server-side on every API call).
export function middleware(request: NextRequest) {
  const hasSession = request.cookies.has("refresh_token");
  const { pathname } = request.nextUrl;

  if (!hasSession && pathname.startsWith("/dashboard")) {
    return NextResponse.redirect(new URL("/login", request.url));
  }
  if (!hasSession && (pathname.startsWith("/contacts") || pathname.startsWith("/calls"))) {
    return NextResponse.redirect(new URL("/login", request.url));
  }
  if (hasSession && pathname === "/login") {
    return NextResponse.redirect(new URL("/dashboard", request.url));
  }

  return NextResponse.next();
}

export const config = {
  matcher: ["/dashboard/:path*", "/contacts/:path*", "/calls/:path*", "/login"],
};
