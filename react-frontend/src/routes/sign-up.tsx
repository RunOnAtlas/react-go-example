import { createFileRoute } from "@tanstack/react-router";
import { SignUp } from "@clerk/clerk-react";

export const Route = createFileRoute("/sign-up")({
  component: () => (
    <div className="flex justify-center items-center min-h-[calc(100vh-4rem)]">
      <SignUp routing="path" path="/sign-up" />
    </div>
  ),
});
