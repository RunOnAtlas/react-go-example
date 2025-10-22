import { createRootRoute, Outlet, Link } from "@tanstack/react-router";
import {
  ClerkProvider,
  SignedIn,
  SignedOut,
  UserButton,
} from "@clerk/clerk-react";
import { AtlasClientProvider } from "@/atlas";

export const Route = createRootRoute({
  component: Component,
});

const clerkPubKey = import.meta.env.VITE_CLERK_PUBLISHABLE_KEY;

function Component() {
  return (
    <ClerkProvider publishableKey={clerkPubKey}>
      <AtlasClientProvider>
        <div className="min-h-screen bg-gray-100">
          <nav className="bg-white shadow-sm">
            <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
              <div className="flex justify-between h-16">
                <div className="flex">
                  <div className="shrink-0 flex items-center">
                    <Link to="/" className="font-bold text-xl text-gray-800">
                      Atlas SDK
                    </Link>
                  </div>
                  <div className="ml-6 flex items-center space-x-4">
                    <Link
                      to="/"
                      className="px-3 py-2 text-sm font-medium text-gray-700 hover:text-gray-900"
                    >
                      Home
                    </Link>
                    <Link
                      to="/customer-portal"
                      className="px-3 py-2 text-sm font-medium text-gray-700 hover:text-gray-900"
                    >
                      Customer Portal
                    </Link>
                    <Link
                      to="/pricing"
                      className="px-3 py-2 text-sm font-medium text-gray-700 hover:text-gray-900"
                    >
                      Pricing
                    </Link>
                  </div>
                </div>
                <div className="flex items-center">
                  <SignedIn>
                    <UserButton afterSignOutUrl="/sign-in" />
                  </SignedIn>
                  <SignedOut>
                    <div className="flex space-x-4">
                      <a
                        href="/sign-in"
                        className="px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 rounded-md"
                      >
                        Sign In
                      </a>
                      <a
                        href="/sign-up"
                        className="px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 rounded-md"
                      >
                        Sign Up
                      </a>
                    </div>
                  </SignedOut>
                </div>
              </div>
            </div>
          </nav>

          <main className="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
            <Outlet />
          </main>
        </div>
      </AtlasClientProvider>
    </ClerkProvider>
  );
}
