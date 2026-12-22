import React, { useCallback, useContext } from "react";
import { Text } from "@radix-ui/themes";
import { produce } from "immer";
import { FormattedMessage, Context } from "../../../intl";
import { LoginIDEmailConfig, LoginIDKeyConfig } from "../../../types";
import { Resource } from "../../../util/resource";
import { SettingsSectionCard } from "../../../components/v2/SettingsSectionCard/SettingsSectionCard";
import CheckboxWithTooltip from "../../../CheckboxWithTooltip";
import CheckboxWithContentLayout from "../../../CheckboxWithContentLayout";
import CustomTagPicker from "../../../CustomTagPicker";
import ExternalLink from "../../../ExternalLink";
import { useTagPickerWithNewTags } from "../../../hook/useInput";
import { LabeledCheckbox } from "./LabeledCheckbox";
import {
  ControlList,
  LoginIDRulesFormState,
  LoginIDRulesSetState,
  useLinesValue,
  useOnChangeModifyDisabled,
  useUpdateLinesValue,
  emailDomainAllowlistSpecifier,
  emailDomainBlocklistSpecifier,
} from "./shared";
import styles from "./LoginIDRules.module.css";

function useEmailConfigCheckboxOnChange<S extends LoginIDRulesFormState>(
  setState: LoginIDRulesSetState<S>,
  key: keyof LoginIDEmailConfig
): (checked: boolean) => void {
  const onChange = useCallback(
    (checked: boolean) => {
      setState((prev) =>
        produce(prev, (prev) => {
          prev.loginIDEmailConfig[key] = checked;
        })
      );
    },
    [key, setState]
  );
  return onChange;
}

export interface EmailRulesProps<S extends LoginIDRulesFormState> {
  resources: Partial<Record<string, Resource>>;
  loginIDKeyConfigsControl: ControlList<LoginIDKeyConfig>;
  loginIDEmailConfig: Required<LoginIDEmailConfig>;
  setState: LoginIDRulesSetState<S>;
  // Set when the per-key settings (create, update, delete) can't be saved:
  // the controls are disabled and this says why.
  keySettingsDisabledReason?: React.ReactNode;
}

export function EmailRules<S extends LoginIDRulesFormState>(
  props: EmailRulesProps<S>
): React.ReactElement {
  const { resources, loginIDEmailConfig, loginIDKeyConfigsControl, setState } =
    props;
  const { keySettingsDisabledReason } = props;
  const keySettingsDisabled = keySettingsDisabledReason != null;
  const { renderToString } = useContext(Context);

  const onChangeCaseSensitive = useEmailConfigCheckboxOnChange(
    setState,
    "case_sensitive"
  );
  const onChangeIgnoreDotSign = useEmailConfigCheckboxOnChange(
    setState,
    "ignore_dot_sign"
  );
  const onChangeBlockPlusSign = useEmailConfigCheckboxOnChange(
    setState,
    "block_plus_sign"
  );

  const onChangeBlocklistEnabled = useCallback(
    (checked: boolean) => {
      setState((prev) =>
        produce(prev, (prev) => {
          prev.loginIDEmailConfig.domain_blocklist_enabled = checked;
          if (prev.loginIDEmailConfig.domain_blocklist_enabled) {
            prev.loginIDEmailConfig.domain_allowlist_enabled = false;
          }
        })
      );
    },
    [setState]
  );
  const {
    selectedItems: blocklist,
    onChange: onChangeBlocklist,
    onResolveSuggestions: onResolveSuggestionsBlocklist,
    onAdd: onAddBlocklist,
  } = useTagPickerWithNewTags(
    useLinesValue(resources, emailDomainBlocklistSpecifier),
    useUpdateLinesValue(setState, emailDomainBlocklistSpecifier)
  );

  const onChangeAllowlistEnabled = useCallback(
    (checked: boolean) => {
      setState((prev) =>
        produce(prev, (prev) => {
          prev.loginIDEmailConfig.domain_allowlist_enabled = checked;
          if (prev.loginIDEmailConfig.domain_allowlist_enabled) {
            prev.loginIDEmailConfig.domain_blocklist_enabled = false;
            prev.loginIDEmailConfig.block_free_email_provider_domains = false;
            prev.loginIDEmailConfig.block_disposable_email_domains = false;
          }
        })
      );
    },
    [setState]
  );
  const {
    selectedItems: allowlist,
    onChange: onChangeAllowlist,
    onResolveSuggestions: onResolveSuggestionsAllowlist,
    onAdd: onAddAllowlist,
  } = useTagPickerWithNewTags(
    useLinesValue(resources, emailDomainAllowlistSpecifier),
    useUpdateLinesValue(setState, emailDomainAllowlistSpecifier)
  );

  const onChangeBlockFreeEmailProviderDomains = useCallback(
    (checked: boolean) => {
      setState((prev) =>
        produce(prev, (prev) => {
          prev.loginIDEmailConfig.block_free_email_provider_domains = checked;
          if (prev.loginIDEmailConfig.block_free_email_provider_domains) {
            prev.loginIDEmailConfig.domain_allowlist_enabled = false;
          }
        })
      );
    },
    [setState]
  );

  const onChangeBlockDisposableEmailDomains = useCallback(
    (checked: boolean) => {
      setState((prev) =>
        produce(prev, (prev) => {
          prev.loginIDEmailConfig.block_disposable_email_domains = checked;
          if (prev.loginIDEmailConfig.block_disposable_email_domains) {
            prev.loginIDEmailConfig.domain_allowlist_enabled = false;
          }
        })
      );
    },
    [setState]
  );

  const onChangeCreateDisabled = useOnChangeModifyDisabled(
    setState,
    "email",
    "create_disabled"
  );
  const onChangeUpdateDisabled = useOnChangeModifyDisabled(
    setState,
    "email",
    "update_disabled"
  );
  const onChangeDeleteDisabled = useOnChangeModifyDisabled(
    setState,
    "email",
    "delete_disabled"
  );

  return (
    <div className={styles.tabCards}>
      <SettingsSectionCard
        contentClassName="gap-4"
        title={
          <FormattedMessage id="LoginMethodConfigurationScreen.email.section.format.title" />
        }
        description={
          <FormattedMessage id="LoginMethodConfigurationScreen.email.section.format.description" />
        }
      >
        <LabeledCheckbox
          label={renderToString(
            "LoginIDConfigurationScreen.email.caseSensitive"
          )}
          checked={loginIDEmailConfig.case_sensitive}
          onCheckedChange={onChangeCaseSensitive}
        />
        <LabeledCheckbox
          label={renderToString(
            "LoginIDConfigurationScreen.email.ignoreDotLocal"
          )}
          checked={loginIDEmailConfig.ignore_dot_sign}
          onCheckedChange={onChangeIgnoreDotSign}
        />
        <CheckboxWithTooltip
          label={renderToString("LoginIDConfigurationScreen.email.blockPlus")}
          checked={loginIDEmailConfig.block_plus_sign}
          tooltipMessageId="LoginIDConfigurationScreen.email.blockPlusTooltipMessage"
          onCheckedChange={onChangeBlockPlusSign}
        />
      </SettingsSectionCard>
      <SettingsSectionCard
        contentClassName="gap-4"
        title={
          <FormattedMessage id="LoginMethodConfigurationScreen.email.section.domains.title" />
        }
        description={
          <FormattedMessage id="LoginMethodConfigurationScreen.email.section.domains.description" />
        }
      >
        <CheckboxWithContentLayout>
          <CheckboxWithTooltip
            label={renderToString(
              "LoginIDConfigurationScreen.email.domainBlocklist"
            )}
            checked={loginIDEmailConfig.domain_blocklist_enabled}
            onCheckedChange={onChangeBlocklistEnabled}
            disabled={loginIDEmailConfig.domain_allowlist_enabled}
            tooltipMessageId="LoginIDConfigurationScreen.email.domainBlocklistTooltipMessage"
          />
          <CustomTagPicker
            inputProps={{
              "aria-label": renderToString(
                "LoginIDConfigurationScreen.email.domainBlocklist"
              ),
            }}
            disabled={!loginIDEmailConfig.domain_blocklist_enabled}
            selectedItems={blocklist}
            onChange={onChangeBlocklist}
            onResolveSuggestions={onResolveSuggestionsBlocklist}
            onAdd={onAddBlocklist}
          />
        </CheckboxWithContentLayout>
        <LabeledCheckbox
          label={
            <FormattedMessage
              id={
                "LoginIDConfigurationScreen.email.blockFreeEmailProviderDomains"
              }
              values={{
                // eslint-disable-next-line react/no-unstable-nested-components
                externalLink: (chunks: React.ReactNode) => (
                  <ExternalLink
                    href="https://github.com/Kikobeats/free-email-domains/blob/master/domains.json"
                    target="_blank"
                    rel="noreferrer"
                  >
                    {chunks}
                  </ExternalLink>
                ),
              }}
            />
          }
          checked={loginIDEmailConfig.block_free_email_provider_domains}
          disabled={loginIDEmailConfig.domain_allowlist_enabled}
          onCheckedChange={onChangeBlockFreeEmailProviderDomains}
        />
        <LabeledCheckbox
          label={
            <FormattedMessage
              id={
                "LoginIDConfigurationScreen.email.blockDisposableEmailDomains"
              }
              values={{
                // eslint-disable-next-line react/no-unstable-nested-components
                externalLink: (chunks: React.ReactNode) => (
                  <ExternalLink
                    href="https://github.com/disposable-email-domains/disposable-email-domains/blob/main/disposable_email_blocklist.conf"
                    target="_blank"
                    rel="noreferrer"
                  >
                    {chunks}
                  </ExternalLink>
                ),
              }}
            />
          }
          checked={loginIDEmailConfig.block_disposable_email_domains}
          disabled={loginIDEmailConfig.domain_allowlist_enabled}
          onCheckedChange={onChangeBlockDisposableEmailDomains}
        />
        <CheckboxWithContentLayout>
          <CheckboxWithTooltip
            label={renderToString(
              "LoginIDConfigurationScreen.email.domainAllowlist"
            )}
            checked={loginIDEmailConfig.domain_allowlist_enabled}
            onCheckedChange={onChangeAllowlistEnabled}
            disabled={loginIDEmailConfig.domain_blocklist_enabled}
            tooltipMessageId="LoginIDConfigurationScreen.email.domainAllowlistTooltipMessage"
          />
          <CustomTagPicker
            inputProps={{
              "aria-label": renderToString(
                "LoginIDConfigurationScreen.email.domainAllowlist"
              ),
            }}
            disabled={!loginIDEmailConfig.domain_allowlist_enabled}
            selectedItems={allowlist}
            onChange={onChangeAllowlist}
            onResolveSuggestions={onResolveSuggestionsAllowlist}
            onAdd={onAddAllowlist}
          />
        </CheckboxWithContentLayout>
      </SettingsSectionCard>
      <SettingsSectionCard
        contentClassName="gap-4"
        title={
          <FormattedMessage id="LoginMethodConfigurationScreen.email.section.userEmailPermissions.title" />
        }
        description={
          <FormattedMessage id="LoginMethodConfigurationScreen.email.section.userEmailPermissions.description" />
        }
      >
        <LabeledCheckbox
          label={renderToString(
            "LoginIDConfigurationScreen.email.create-disabled"
          )}
          checked={
            loginIDKeyConfigsControl.find((a) => a.value.type === "email")
              ?.value.create_disabled ?? false
          }
          disabled={keySettingsDisabled}
          onCheckedChange={onChangeCreateDisabled}
        />
        <LabeledCheckbox
          label={renderToString(
            "LoginIDConfigurationScreen.email.update-disabled"
          )}
          checked={
            loginIDKeyConfigsControl.find((a) => a.value.type === "email")
              ?.value.update_disabled ?? false
          }
          disabled={keySettingsDisabled}
          onCheckedChange={onChangeUpdateDisabled}
        />
        <LabeledCheckbox
          label={renderToString(
            "LoginIDConfigurationScreen.email.delete-disabled"
          )}
          checked={
            loginIDKeyConfigsControl.find((a) => a.value.type === "email")
              ?.value.delete_disabled ?? false
          }
          disabled={keySettingsDisabled}
          onCheckedChange={onChangeDeleteDisabled}
        />
        {keySettingsDisabled ? (
          <Text as="p" size="2" color="gray">
            {keySettingsDisabledReason}
          </Text>
        ) : null}
      </SettingsSectionCard>
    </div>
  );
}
