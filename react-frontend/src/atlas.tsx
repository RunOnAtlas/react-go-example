import { useAuth, useClerk, useUser } from "@clerk/clerk-react";
import { AtlasProvider } from "@runonatlas/react";
import { useCallback } from "react";

export function AtlasClientProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const { getToken, userId } = useAuth();
  const { user } = useUser();
  const { openSignIn } = useClerk();

  const loginCallback = useCallback(() => {
    openSignIn();
  }, [openSignIn]);

  return (
    <AtlasProvider
      getAdditionalRequestHeaders={() =>
        Promise.resolve({ current_org_header: "org123" })
      }
      getAuth={getToken}
      loginCallback={loginCallback}
      host="http://localhost:9876"
      userEmail={user?.primaryEmailAddress?.emailAddress}
      userId={userId}
      userName={user?.fullName}
    >
      {children}
    </AtlasProvider>
  );
}
