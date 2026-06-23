import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';

// Define the route pathways that require an active authentication cookie
const protectedRoutes = ['/dashboard', '/onboarding'];
// Define routes that logged-in users shouldn't see anymore
const publicOnlyRoutes = ['/login', '/register'];

export function middleware(request: NextRequest) {
  const path = request.nextUrl.pathname;
  
  // 1. Extract our secure HttpOnly cookie drop
  const token = request.cookies.get('access_token')?.value;

  // 2. Security Guard: Trying to access a protected route without a token
  if (protectedRoutes.includes(path) && !token) {
    return NextResponse.redirect(new URL('/login', request.url));
  }

  // 3. Flow Guard: Trying to access login/register when already authenticated
  if (publicOnlyRoutes.includes(path) && token) {
    return NextResponse.redirect(new URL('/dashboard', request.url));
  }

  return NextResponse.next();
}

// Configure the Next.js matcher to run this middleware on specific paths
export const config = {
  matcher: [
    '/dashboard/:path*', 
    '/onboarding/:path*', 
    '/login', 
    '/register'
  ],
};