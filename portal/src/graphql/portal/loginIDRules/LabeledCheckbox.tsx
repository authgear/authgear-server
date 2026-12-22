import React, { ReactNode, useCallback } from "react";
import cn from "classnames";
import { Checkbox, Text } from "@radix-ui/themes";
import styles from "./LoginIDRules.module.css";

interface LabeledCheckboxProps {
  label?: ReactNode;
  checked?: boolean;
  disabled?: boolean;
  className?: string;
  onCheckedChange?: (checked: boolean) => void;
}

export function LabeledCheckbox(
  props: LabeledCheckboxProps
): React.ReactElement {
  const { label, checked, disabled, className, onCheckedChange } = props;
  const handleCheckedChange = useCallback(
    (checked: boolean | "indeterminate") => {
      if (checked === "indeterminate") {
        return;
      }
      onCheckedChange?.(checked);
    },
    [onCheckedChange]
  );
  return (
    <label className={cn(styles.checkboxRow, className)}>
      <Checkbox
        checked={checked ?? false}
        disabled={disabled}
        onCheckedChange={handleCheckedChange}
      />
      <Text size="2">{label}</Text>
    </label>
  );
}
