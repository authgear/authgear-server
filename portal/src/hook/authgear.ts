import authgear, { Page } from "@authgear/web";
import { useSystemConfig } from "../context/SystemConfigContext";
import { useCallback } from "react";

// path is the settings page to open, e.g. "/settings/authorized-apps".
export function useSettingsAnchor(path: string = Page.Settings): {
  href: string;
  onClick: (e?: React.SyntheticEvent<HTMLElement>) => void;
} {
  const { authgearEndpoint, authgearWebSDKSessionType } = useSystemConfig();
  const settingURL = authgearEndpoint + path;
  const onClickSettings = useCallback(
    (e?: React.SyntheticEvent<HTMLElement>) => {
      if (e == null) {
        return;
      }
      switch (authgearWebSDKSessionType) {
        case "cookie":
          // We already have idp session,
          // just let the anchor handle the navigation.
          return;
        case "refresh_token":
          // We don't have idp session if using refresh token.
          // Use the sdk to open settings.
          e.preventDefault();
          e.stopPropagation();
          // open() sends the user to the given path; Page lists only two of them.
          authgear.open(path as Page, { openInSameTab: true });
      }
    },
    [authgearWebSDKSessionType, path]
  );

  return {
    href: settingURL,
    onClick: onClickSettings,
  };
}
