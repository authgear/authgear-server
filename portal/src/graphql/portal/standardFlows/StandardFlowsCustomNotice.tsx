import React from "react";
import { FormattedMessage } from "../../../intl";
import { Callout } from "../../../components/v2/Callout/Callout";
import { useAppFeatures } from "../../../hook/useAppFeatures";
import { useAppAndSecretConfigQuery } from "../query/appAndSecretConfigQuery";
import { isStandardMode } from "./standardFlows";

// Shown on pages that shape the standard flows, when the project uses custom
// flows: only flows still marked standard are rewritten on save.
export function StandardFlowsCustomNotice({
  appID,
}: {
  appID: string;
}): React.ReactElement | null {
  const { isEnabled } = useAppFeatures(appID);
  const { rawAppConfig } = useAppAndSecretConfigQuery(appID);
  if (!isEnabled("authFlowBuilder") || rawAppConfig == null) {
    return null;
  }
  if (isStandardMode(rawAppConfig)) {
    return null;
  }
  return (
    <Callout
      className="w-full"
      type="info"
      showCloseButton={false}
      text={<FormattedMessage id="StandardFlows.custom-notice" />}
    />
  );
}
