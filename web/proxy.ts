import { NextResponse, type NextRequest } from "next/server";
import { buildCsp, createNonce } from "@/lib/csp";

// Sets the Content-Security-Policy with a fresh nonce on every response.
// Next.js reads the nonce from the request's CSP header and puts it on the
// inline scripts it renders, so the pages must be rendered per request
// (see app/layout.tsx). Production only: the dev server needs eval and HMR.
export function proxy(request: NextRequest) {
  if (process.env.NODE_ENV !== "production") return NextResponse.next();

  const csp = buildCsp(createNonce());
  const requestHeaders = new Headers(request.headers);
  requestHeaders.set("Content-Security-Policy", csp);

  const response = NextResponse.next({ request: { headers: requestHeaders } });
  response.headers.set("Content-Security-Policy", csp);
  return response;
}
