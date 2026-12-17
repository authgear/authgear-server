import React, { useState } from "react";
import { InfoCircledIcon } from "@radix-ui/react-icons";
import { FormattedMessage } from "../../../intl";
import { PrimaryButton } from "../../../components/v2/Button/PrimaryButton/PrimaryButton";
import { SecondaryButton } from "../../../components/v2/Button/SecondaryButton/SecondaryButton";
import { ConfirmationDialog } from "../../../components/v2/ConfirmationDialog/ConfirmationDialog";
import styles from "./UserProfileUnsavedBar.module.css";

export interface UnsavedAttributeChip {
  id: string;
  name: string;
}

export interface UserProfileUnsavedBarProps {
  visible: boolean;
  chips: UnsavedAttributeChip[];
  onSelectChip?: (id: string) => void;
  canSave: boolean;
  canReset: boolean;
  isUpdating: boolean;
  onSave: () => void;
  onDiscard: () => void;
}

export function UserProfileUnsavedBar(
  props: UserProfileUnsavedBarProps
): React.ReactElement | null {
  const {
    visible,
    chips,
    onSelectChip,
    canSave,
    canReset,
    isUpdating,
    onSave,
    onDiscard,
  } = props;
  const [confirmOpen, setConfirmOpen] = useState(false);

  if (!visible) return null;

  return (
    <>
      <div className={styles.bar} role="region" aria-live="polite">
        <InfoCircledIcon
          className={styles.icon}
          width={16}
          height={16}
          aria-hidden="true"
        />
        <span className={styles.chips}>
          {chips.length > 0 ? (
            <>
              <span>
                <FormattedMessage
                  id="UserProfile.unsaved.count"
                  values={{ count: chips.length }}
                />
              </span>
              {chips.map((chip) => (
                <button
                  key={chip.id}
                  type="button"
                  className={styles.chip}
                  onClick={() => onSelectChip?.(chip.id)}
                >
                  {chip.name}
                </button>
              ))}
            </>
          ) : (
            <FormattedMessage id="SaveFunctionBar.message" />
          )}
        </span>
        <div className={styles.actions}>
          <SecondaryButton
            size="2"
            disabled={!canReset || isUpdating}
            onClick={() => setConfirmOpen(true)}
            text={<FormattedMessage id="SaveFunctionBar.discard" />}
          />
          <PrimaryButton
            size="2"
            disabled={!canSave}
            loading={isUpdating}
            onClick={onSave}
            text={<FormattedMessage id="save" />}
          />
        </div>
      </div>

      <ConfirmationDialog
        open={confirmOpen}
        onOpenChange={setConfirmOpen}
        title={<FormattedMessage id="FormContainer.reset-dialog.title" />}
        description={
          <FormattedMessage id="FormContainer.reset-dialog.message" />
        }
        confirmText={
          <FormattedMessage id="FormContainer.reset-dialog.confirm" />
        }
        cancelText={<FormattedMessage id="cancel" />}
        onCancel={() => setConfirmOpen(false)}
        onConfirm={() => {
          setConfirmOpen(false);
          onDiscard();
        }}
      />
    </>
  );
}
