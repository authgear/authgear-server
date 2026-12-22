import React, { useCallback, useContext, useMemo } from "react";
import { produce } from "immer";
import { Flex, RadioGroup, Text } from "@radix-ui/themes";
import { FormattedMessage, Context } from "../../../intl";
import {
  LoginIDKeyConfig,
  PhoneInputConfig,
  PhoneInputFeatureConfig,
  LibphonenumberValidationMethod,
} from "../../../types";
import { SettingsSectionCard } from "../../../components/v2/SettingsSectionCard/SettingsSectionCard";
import { Callout } from "../../../components/v2/Callout/Callout";
import { Toggle } from "../../../components/v2/Toggle/Toggle";
import ExternalLink from "../../../ExternalLink";
import Link from "../../../Link";
import { makeHelpDeskURL } from "../../../util/helpDesk";
import { useAppContext } from "../../../context/AppContext";
import { useViewerQuery } from "../query/viewerQuery";
import PhoneInputListWidget from "../PhoneInputListWidget";
import { LabeledCheckbox } from "./LabeledCheckbox";
import {
  ControlList,
  PhoneRulesFormState,
  LoginIDRulesSetState,
  useOnChangeModifyDisabled,
} from "./shared";
import styles from "./LoginIDRules.module.css";

export interface PhoneRulesProps<S extends PhoneRulesFormState> {
  appID: string;
  loginIDKeyConfigsControl: ControlList<LoginIDKeyConfig>;
  phoneInputConfig: Required<PhoneInputConfig>;
  phoneInputFeatureConfig?: PhoneInputFeatureConfig;
  setState: LoginIDRulesSetState<S>;
  // Set when the per-key settings (create, update, delete) can't be saved:
  // the controls are disabled and this says why.
  keySettingsDisabledReason?: React.ReactNode;
}

export function PhoneRules<S extends PhoneRulesFormState>(
  props: PhoneRulesProps<S>
): React.ReactElement {
  const {
    appID,
    phoneInputConfig,
    loginIDKeyConfigsControl,
    phoneInputFeatureConfig,
    setState,
  } = props;
  const { keySettingsDisabledReason } = props;
  const keySettingsDisabled = keySettingsDisabledReason != null;
  const { renderToString } = useContext(Context);
  // The header already loads the viewer. If it failed, the link still works
  // and the help desk form just asks for email and name.
  const { viewer } = useViewerQuery({ fetchPolicy: "cache-first" });
  // appID here is the GraphQL node ID; the help desk wants the plain project ID.
  const { appID: rawAppID } = useAppContext();
  const helpDeskURL = makeHelpDeskURL({
    purpose: "sms-otp",
    projectID: rawAppID,
    email: viewer?.email,
    fullName: viewer?.formattedName,
  });

  const onChangePhoneList = useCallback(
    (allowlist: string[], pinnedList: string[]) => {
      setState((prev) =>
        produce(prev, (prev) => {
          prev.phoneInputConfig.allowlist = allowlist;
          prev.phoneInputConfig.pinned_list = pinnedList;
        })
      );
    },
    [setState]
  );

  const onChangePreselectByIP = useCallback(
    (checked: boolean) => {
      setState((prev) =>
        produce(prev, (prev) => {
          prev.phoneInputConfig.preselect_by_ip_disabled = !checked;
        })
      );
    },
    [setState]
  );

  const onChangeCreateDisabled = useOnChangeModifyDisabled(
    setState,
    "phone",
    "create_disabled"
  );
  const onChangeUpdateDisabled = useOnChangeModifyDisabled(
    setState,
    "phone",
    "update_disabled"
  );
  const onChangeDeleteDisabled = useOnChangeModifyDisabled(
    setState,
    "phone",
    "delete_disabled"
  );

  const phoneValidationOptions = useMemo(() => {
    return [
      {
        value: LibphonenumberValidationMethod.isPossibleNumber,
        label: (
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.validation.options.isPossibleNumber" />
        ),
      },
      {
        value: LibphonenumberValidationMethod.isValidNumber,
        label: (
          <FormattedMessage
            id="LoginMethodConfigurationScreen.phone.validation.options.isValidNumber"
            values={{
              // eslint-disable-next-line react/no-unstable-nested-components
              ExternalLink: (chunks: React.ReactNode) => (
                <ExternalLink href="https://github.com/google/libphonenumber/blob/master/FAQ.md#what-does-it-mean-for-a-phone-number-to-be-valid">
                  {chunks}
                </ExternalLink>
              ),
            }}
          />
        ),
      },
    ];
  }, []);

  const onPhoneValidationMethodChange = useCallback(
    (value: string) => {
      setState((prev) => {
        return {
          ...prev,
          phoneInputConfig: {
            ...prev.phoneInputConfig,
            validation: {
              implementation: "libphonenumber",
              libphonenumber: {
                validation_method: value as LibphonenumberValidationMethod,
              },
            },
          },
        };
      });
    },
    [setState]
  );

  return (
    <div className={styles.tabCards}>
      <SettingsSectionCard
        contentClassName="gap-4"
        title={
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.section.countries.title" />
        }
        description={
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.section.countries.description" />
        }
      >
        <>
          {phoneInputFeatureConfig?.allowlist &&
          phoneInputFeatureConfig.allowlist.length > 0 ? (
            <Callout
              type="info"
              showCloseButton={false}
              text={
                <FormattedMessage
                  id="FeatureConfig.phone-input.allowlist.restricted"
                  values={{
                    // eslint-disable-next-line react/no-unstable-nested-components
                    applicationLink: (chunks: React.ReactNode) => (
                      <ExternalLink href={helpDeskURL}>{chunks}</ExternalLink>
                    ),
                    // eslint-disable-next-line react/no-unstable-nested-components
                    billingLink: (chunks: React.ReactNode) => (
                      <Link to={`/project/${appID}/billing`}>{chunks}</Link>
                    ),
                  }}
                />
              }
            />
          ) : null}
          <PhoneInputListWidget
            disabled={false}
            allowedAlpha2={phoneInputConfig.allowlist}
            pinnedAlpha2={phoneInputConfig.pinned_list}
            featureAllowlist={phoneInputFeatureConfig?.allowlist}
            onChange={onChangePhoneList}
          />
        </>
      </SettingsSectionCard>

      <SettingsSectionCard
        contentClassName="gap-4"
        title={
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.section.preSelectCountryCode.title" />
        }
        description={
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.section.preSelectCountryCode.description" />
        }
      >
        <Toggle
          text={renderToString(
            "LoginIDConfigurationScreen.phone.preselect-by-ip"
          )}
          checked={phoneInputConfig.preselect_by_ip_disabled !== true}
          onCheckedChange={onChangePreselectByIP}
        />
      </SettingsSectionCard>

      <SettingsSectionCard
        contentClassName="gap-4"
        title={
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.section.phoneNumberValidation.title" />
        }
        description={
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.section.phoneNumberValidation.description" />
        }
      >
        <RadioGroup.Root
          value={
            phoneInputConfig.validation.libphonenumber?.validation_method ?? ""
          }
          onValueChange={onPhoneValidationMethodChange}
        >
          <Flex direction="column" gap="3">
            {phoneValidationOptions.map((option) => (
              <Text
                key={option.value}
                as="label"
                size="2"
                className={styles.radioOption}
              >
                <Flex gap="2" align="center">
                  <RadioGroup.Item value={option.value} />
                  <span>{option.label}</span>
                </Flex>
              </Text>
            ))}
          </Flex>
        </RadioGroup.Root>
      </SettingsSectionCard>

      <SettingsSectionCard
        contentClassName="gap-4"
        title={
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.section.userPhoneNumberPermissions.title" />
        }
        description={
          <FormattedMessage id="LoginMethodConfigurationScreen.phone.section.userPhoneNumberPermissions.description" />
        }
      >
        <>
          <LabeledCheckbox
            label={renderToString(
              "LoginIDConfigurationScreen.phone.create-disabled"
            )}
            checked={
              loginIDKeyConfigsControl.find((a) => a.value.type === "phone")
                ?.value.create_disabled ?? false
            }
            disabled={keySettingsDisabled}
            onCheckedChange={onChangeCreateDisabled}
          />
          <LabeledCheckbox
            label={renderToString(
              "LoginIDConfigurationScreen.phone.update-disabled"
            )}
            checked={
              loginIDKeyConfigsControl.find((a) => a.value.type === "phone")
                ?.value.update_disabled ?? false
            }
            disabled={keySettingsDisabled}
            onCheckedChange={onChangeUpdateDisabled}
          />
          <LabeledCheckbox
            label={renderToString(
              "LoginIDConfigurationScreen.phone.delete-disabled"
            )}
            checked={
              loginIDKeyConfigsControl.find((a) => a.value.type === "phone")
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
        </>
      </SettingsSectionCard>
    </div>
  );
}
