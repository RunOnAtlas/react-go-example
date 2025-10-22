import { createFileRoute } from "@tanstack/react-router";
import { PricingComponent } from "@runonatlas/react";

export const Route = createFileRoute("/pricing")({
  component: Pricing,
});

function Pricing() {
  return (
    <PricingComponent successUrl={"http://localhost:5173/customer-portal"} />
  );
}
