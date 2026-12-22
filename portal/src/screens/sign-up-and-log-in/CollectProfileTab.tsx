import React, { useCallback, useContext, useMemo } from "react";
import { produce } from "immer";
import {
  Button,
  Checkbox,
  DropdownMenu,
  IconButton,
  Text,
} from "@radix-ui/themes";
import { MinusCircledIcon, PlusCircledIcon } from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../intl";
import Link from "../../Link";
import { SettingsSectionCard } from "../../components/v2/SettingsSectionCard/SettingsSectionCard";
import { CardTable } from "../../components/v2/CardTable/CardTable";
import {
  CustomAttributeType,
  CustomAttributesAttributeConfig,
  PortalAPIAppConfig,
} from "../../types";
import {
  fillablePointers,
  knownPointers,
  neverFillable,
} from "../../graphql/portal/authflows/edit/checks";
import { formFieldLabel } from "../../graphql/portal/authflows/sketches";
import { PageState } from "./model";
import styles from "./CollectProfileTab.module.css";

export interface CollectProfileTabProps {
  appID: string;
  state: PageState;
  setState: (fn: (s: PageState) => PageState) => void;
  // The effective app config: the project's attributes are read from it.
  config: PortalAPIAppConfig;
}

type SetPageState = CollectProfileTabProps["setState"];

const customAttributeTypeIDs: Record<CustomAttributeType, string> = {
  string: "custom-attribute-type.string",
  number: "custom-attribute-type.number",
  integer: "custom-attribute-type.integer",
  enum: "custom-attribute-type.enum",
  phone_number: "custom-attribute-type.phone_number",
  email: "custom-attribute-type.email",
  url: "custom-attribute-type.url",
  country_code: "custom-attribute-type.country_code",
  boolean: "custom-attribute-type.boolean",
};

// The builder's field picker gives the same reasons (StepForm.tsx).
type NotFillableReason = "identity" | "address" | "access";

const notFillableReasonIDs: Record<NotFillableReason, string> = {
  identity: "AuthFlowsScreen.edit.form.field.reason.identity",
  address: "AuthFlowsScreen.edit.form.field.reason.address",
  access: "AuthFlowsScreen.edit.form.field.reason.access",
};

function notFillableReason(pointer: string): NotFillableReason {
  if (pointer.startsWith("/address/")) {
    return "address";
  }
  return neverFillable(pointer) ? "identity" : "access";
}

function attributesPath(
  appID: string,
  pointer: string,
  customAttributes: CustomAttributesAttributeConfig[]
): string {
  return `/project/${encodeURIComponent(appID)}/configuration/user-profile/${
    customAttributes.some((a) => a.pointer === pointer)
      ? "custom-attributes"
      : "standard-attributes"
  }`;
}

function FieldRow(props: {
  appID: string;
  pointer: string;
  required: boolean;
  fillable: boolean;
  known: boolean;
  customAttributes: CustomAttributesAttributeConfig[];
  setState: SetPageState;
}) {
  const {
    appID,
    pointer,
    required,
    fillable,
    known,
    customAttributes,
    setState,
  } = props;
  const { renderToString } = useContext(Context);
  const label = formFieldLabel(pointer, customAttributes, renderToString);
  const custom = customAttributes.find((a) => a.pointer === pointer);

  const onRequiredChange = useCallback(
    (checked: boolean | "indeterminate") => {
      setState((s) =>
        produce(s, (s) => {
          const f = s.formFields.find((f) => f.pointer === pointer);
          if (f != null) {
            f.required = checked === true;
          }
        })
      );
    },
    [setState, pointer]
  );

  const onRemove = useCallback(() => {
    setState((s) =>
      produce(s, (s) => {
        s.formFields = s.formFields.filter((f) => f.pointer !== pointer);
      })
    );
  }, [setState, pointer]);

  const removeLabel = renderToString("SignUpAndLogInScreen.profile.remove", {
    field: label,
  });

  // A field written earlier can stop being fillable when its attribute's
  // access changes or the attribute is removed.
  let problem: React.ReactNode = null;
  if (!fillable) {
    if (!known) {
      problem = (
        <FormattedMessage
          id="SignUpAndLogInScreen.profile.field-unknown"
          values={{ attribute: label }}
        />
      );
    } else if (neverFillable(pointer)) {
      problem = (
        <FormattedMessage
          id="SignUpAndLogInScreen.profile.field-never-fillable"
          values={{ attribute: label }}
        />
      );
    } else {
      problem = (
        <FormattedMessage
          id="SignUpAndLogInScreen.profile.field-not-fillable"
          values={{
            attribute: label,
            // eslint-disable-next-line react/no-unstable-nested-components
            link: (chunks: React.ReactNode) => (
              <Link to={attributesPath(appID, pointer, customAttributes)}>
                {chunks}
              </Link>
            ),
          }}
        />
      );
    }
  }

  return (
    <CardTable.Row>
      <CardTable.Cell className={styles.colField}>
        <Text size="2" weight="medium">
          {label}
        </Text>
        {problem != null ? (
          <Text as="p" size="1" color="red" className={styles.problem}>
            {problem}
          </Text>
        ) : null}
      </CardTable.Cell>
      <CardTable.Cell className={styles.colType}>
        <Text size="2" color="gray">
          {custom != null ? (
            <FormattedMessage
              id="SignUpAndLogInScreen.profile.type.custom"
              values={{
                type: renderToString(customAttributeTypeIDs[custom.type]),
              }}
            />
          ) : (
            <FormattedMessage id="SignUpAndLogInScreen.profile.type.standard" />
          )}
        </Text>
      </CardTable.Cell>
      <CardTable.Cell className={styles.colPointer}>
        <Text size="2">
          <code>{pointer}</code>
        </Text>
      </CardTable.Cell>
      <CardTable.Cell className={styles.colRequired}>
        <Checkbox
          checked={required}
          onCheckedChange={onRequiredChange}
          aria-label={renderToString(
            "SignUpAndLogInScreen.profile.required.label",
            { field: label }
          )}
        />
      </CardTable.Cell>
      <CardTable.Cell className={styles.colRemove}>
        <IconButton
          variant="ghost"
          color="gray"
          size="2"
          onClick={onRemove}
          aria-label={removeLabel}
        >
          <MinusCircledIcon />
        </IconButton>
      </CardTable.Cell>
    </CardTable.Row>
  );
}

export function CollectProfileTab(
  props: CollectProfileTabProps
): React.ReactElement {
  const { appID, state, setState, config } = props;
  const { renderToString } = useContext(Context);

  const customAttributes = useMemo(
    () => config.user_profile?.custom_attributes?.attributes ?? [],
    [config]
  );
  const fillable = useMemo(() => fillablePointers(config), [config]);
  const known = useMemo(() => knownPointers(config), [config]);
  const unavailable = useMemo(
    () => known.filter((p) => !fillable.includes(p)),
    [known, fillable]
  );
  const addable = fillable.filter(
    (p) => !state.formFields.some((f) => f.pointer === p)
  );
  const label = (p: string) =>
    formFieldLabel(p, customAttributes, renderToString);

  const nothingToAdd = addable.length === 0 && unavailable.length === 0;

  const onAdd = useCallback(
    (pointer: string) => {
      setState((s) =>
        produce(s, (s) => {
          if (!s.formFields.some((f) => f.pointer === pointer)) {
            s.formFields.push({ pointer, required: false });
          }
        })
      );
    },
    [setState]
  );

  return (
    <div className={styles.tab}>
      <SettingsSectionCard
        layout="stacked"
        contentClassName={styles.sectionContent}
        title={<FormattedMessage id="SignUpAndLogInScreen.profile.title" />}
      >
        <div className={styles.head}>
          <div className={styles.headText}>
            <Text as="p" size="2" weight="medium">
              <FormattedMessage id="SignUpAndLogInScreen.profile.heading" />
            </Text>
            <Text as="p" size="2" color="gray">
              <FormattedMessage id="SignUpAndLogInScreen.profile.hint" />
            </Text>
          </div>
          <DropdownMenu.Root>
            <DropdownMenu.Trigger>
              <Button variant="soft" size="2" disabled={nothingToAdd}>
                <PlusCircledIcon />
                <FormattedMessage id="SignUpAndLogInScreen.profile.add" />
              </Button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content align="end">
              {addable.map((p) => (
                <DropdownMenu.Item key={p} onSelect={() => onAdd(p)}>
                  {label(p)}
                </DropdownMenu.Item>
              ))}
              {addable.length === 0 ? (
                <DropdownMenu.Item disabled={true}>
                  <FormattedMessage id="SignUpAndLogInScreen.profile.add.none" />
                </DropdownMenu.Item>
              ) : null}
              {unavailable.length > 0 ? (
                <>
                  <DropdownMenu.Separator />
                  <DropdownMenu.Label>
                    <FormattedMessage id="AuthFlowsScreen.edit.form.field.unavailable" />
                  </DropdownMenu.Label>
                  {unavailable.map((p) => (
                    <DropdownMenu.Item key={p} disabled={true}>
                      {renderToString(
                        notFillableReasonIDs[notFillableReason(p)],
                        { attribute: label(p) }
                      )}
                    </DropdownMenu.Item>
                  ))}
                </>
              ) : null}
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        </div>
        {state.formFields.length > 0 ? (
          <CardTable className={styles.table}>
            <CardTable.Header>
              <CardTable.HeaderCell className={styles.colField}>
                <FormattedMessage id="SignUpAndLogInScreen.profile.column.field" />
              </CardTable.HeaderCell>
              <CardTable.HeaderCell className={styles.colType}>
                <FormattedMessage id="SignUpAndLogInScreen.profile.column.type" />
              </CardTable.HeaderCell>
              <CardTable.HeaderCell className={styles.colPointer}>
                <FormattedMessage id="SignUpAndLogInScreen.profile.column.attribute" />
              </CardTable.HeaderCell>
              <CardTable.HeaderCell className={styles.colRequired}>
                <FormattedMessage id="SignUpAndLogInScreen.profile.column.required" />
              </CardTable.HeaderCell>
              <CardTable.HeaderCell className={styles.colRemove} />
            </CardTable.Header>
            {state.formFields.map((f) => (
              <FieldRow
                key={f.pointer}
                appID={appID}
                pointer={f.pointer}
                required={f.required}
                fillable={fillable.includes(f.pointer)}
                known={known.includes(f.pointer)}
                customAttributes={customAttributes}
                setState={setState}
              />
            ))}
          </CardTable>
        ) : (
          <Text as="p" size="2" color="gray" className={styles.empty}>
            <FormattedMessage id="SignUpAndLogInScreen.profile.empty" />
          </Text>
        )}
        {unavailable.some((p) => notFillableReason(p) === "access") ? (
          <Text as="p" size="2" color="gray" className={styles.empty}>
            <FormattedMessage
              id="AuthFlowsScreen.edit.form.field.unavailable.note"
              values={{
                // eslint-disable-next-line react/no-unstable-nested-components
                standard: (chunks: React.ReactNode) => (
                  <Link
                    to={`/project/${encodeURIComponent(
                      appID
                    )}/configuration/user-profile/standard-attributes`}
                  >
                    {chunks}
                  </Link>
                ),
                // eslint-disable-next-line react/no-unstable-nested-components
                custom: (chunks: React.ReactNode) => (
                  <Link
                    to={`/project/${encodeURIComponent(
                      appID
                    )}/configuration/user-profile/custom-attributes`}
                  >
                    {chunks}
                  </Link>
                ),
              }}
            />
          </Text>
        ) : null}
        <div className={styles.note}>
          <Text as="p" size="2" className={styles.noteText}>
            <FormattedMessage id="SignUpAndLogInScreen.profile.custom-text" />
          </Text>
          <Link
            to={`/project/${encodeURIComponent(appID)}/branding/custom-text`}
          >
            <FormattedMessage id="SignUpAndLogInScreen.profile.custom-text.open" />
          </Link>
        </div>
      </SettingsSectionCard>
    </div>
  );
}
