import React from "react";
import { useParams } from "react-router-dom";
import { AppFeature } from "./appFeatures";
import { useAppFeatures } from "./hook/useAppFeatures";
import ShowError from "./ShowError";

interface AppFeatureGateProps {
  feature: AppFeature;
  children: React.ReactNode;
  // Rendered when the feature is unavailable, and while loading or on error
  // unless loading is given.
  fallback?: React.ReactNode;
  // Rendered while loading. When given, a load error shows with a retry
  // instead of the fallback.
  loading?: React.ReactNode;
}

// AppFeatureGate renders children only when the feature is enabled for the
// current project. For pages, add the path to APP_FEATURES instead.
const AppFeatureGate: React.VFC<AppFeatureGateProps> = function AppFeatureGate({
  feature,
  children,
  fallback = null,
  loading,
}) {
  const { appID } = useParams() as { appID: string };
  const { isEnabled, isLoading, loadError, reload } = useAppFeatures(appID);
  if (loading !== undefined) {
    if (isLoading) {
      return <>{loading}</>;
    }
    if (loadError != null) {
      return <ShowError error={loadError} onRetry={reload} />;
    }
  }
  return <>{isEnabled(feature) ? children : fallback}</>;
};

export default AppFeatureGate;
