import { createFileRoute } from "@tanstack/react-router";
import {
  useCustomerFeatures,
  CustomerPortalComponent,
} from "@runonatlas/react";

export const Route = createFileRoute("/customer-portal")({
  component: CustomerPortalPage,
});

function CustomerPortalPage() {
  const { features } = useCustomerFeatures();

  return (
    <>
      {features && features.length > 0 && (
        <div style={{ fontFamily: "sans-serif" }}>
          <h2>Your Plan Features</h2>
          <table style={{ width: "100%", borderCollapse: "collapse" }}>
            <thead>
              <tr style={{ backgroundColor: "#f5f5f5" }}>
                <th style={thStyle}>Feature</th>
                <th style={thStyle}>Allowed</th>
                <th style={thStyle}>Included</th>
              </tr>
            </thead>
            <tbody>
              {features?.map((feature) => (
                <tr key={feature.id}>
                  <td style={tdStyle}>{feature.id}</td>
                  <td style={tdStyle}>
                    <span style={{ color: feature.allowed ? "green" : "red" }}>
                      {feature.allowed ? "Yes" : "No"}
                    </span>
                  </td>
                  <td style={tdStyle}>{feature.included ? "Yes" : "No"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <CustomerPortalComponent
        successUrl={"http://localhost:5173/customer-portal"}
      />
    </>
  );
}

const thStyle = {
  borderBottom: "1px solid #ccc",
  padding: "8px",
  textAlign: "left" as const,
};

const tdStyle = {
  borderBottom: "1px solid #eee",
  padding: "8px",
};
