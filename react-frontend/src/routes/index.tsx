import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { SignedIn, SignedOut, SignInButton, useAuth } from "@clerk/clerk-react";
import { FeatureProtect } from "@runonatlas/react";

export const Route = createFileRoute("/")({
  component: CaptionGenerator,
});

function CaptionGenerator() {
  const [input, setInput] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);
  const [data, setData] = useState<string[] | null>(null);
  const { getToken } = useAuth();

  const handleGenerate = async () => {
    if (!input.trim()) return;
    try {
      setIsLoading(true);
      const response = await fetch("http://localhost:9876/api/captions", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${await getToken()}`,
        },
        body: JSON.stringify({ prompt: input }),
      });
      const data = await response.json();
      setData(data.captions);
      setError(null);
    } catch (error) {
      setData(null);
      setError(error as Error);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="max-w-2xl mx-auto p-6">
      <h1 className="text-3xl font-bold mb-6">Instagram Caption Generator</h1>

      <SignedOut>
        <div className="mb-6 p-4 bg-amber-50 border border-amber-200 rounded-lg text-amber-700">
          <div className="flex flex-col space-y-3">
            <span>
              ⚠️ You're not signed in. Your generated captions will be lost when
              you refresh the page.
            </span>
            <SignInButton mode="modal">
              <button className="w-fit px-4 py-2 bg-emerald-500 text-white rounded-lg hover:bg-amber-700 transition-colors duration-200">
                Sign In
              </button>
            </SignInButton>
          </div>
        </div>
      </SignedOut>

      <SignedIn>
        <FeatureProtect
          features={["standard-api-calls"]}
          disallowedFallback={<div>Feature not available</div>}
        >
          <div className="space-y-4">
            <textarea
              value={input}
              onChange={(e) => setInput(e.target.value)}
              placeholder="Describe your post or enter keywords..."
              className="w-full h-32 p-3 border rounded-lg resize-none focus:outline-none focus:ring-2 focus:ring-blue-500"
            />

            <button
              onClick={handleGenerate}
              disabled={isLoading || !input.trim()}
              className="w-full py-3 px-4 bg-emerald-500 text-white rounded-lg hover:bg-emerald-600 disabled:bg-gray-400 disabled:cursor-not-allowed transition-colors duration-200 shadow-lg hover:shadow-xl font-medium text-lg"
            >
              {isLoading ? "Generating..." : "Generate Captions"}
            </button>

            {data && (
              <div className="mt-6 space-y-4">
                <h2 className="text-xl font-semibold">Generated Captions:</h2>
                <div className="space-y-3">
                  {data.map((caption: string, index: number) => (
                    <div
                      key={index}
                      className="p-4 bg-gray-50 rounded-lg border hover:bg-gray-100 cursor-pointer"
                      onClick={() => navigator.clipboard.writeText(caption)}
                    >
                      {caption}
                    </div>
                  ))}
                </div>
              </div>
            )}

            {error && (
              <div className="mt-4 p-4 bg-red-50 text-red-600 rounded-lg">
                Failed to generate captions. Please try again.
              </div>
            )}
          </div>
        </FeatureProtect>
      </SignedIn>
    </div>
  );
}
