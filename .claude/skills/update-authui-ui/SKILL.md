---
name: update-authui-ui
description: Rules for styling AuthUI (authflowv2) pages: login, signup, verification code and settings. Use before adding or editing CSS in authui/src/authflowv2 or classes in resources/authgear/templates/**/web/authflowv2. Covers reusing existing components, design tokens, per-component CSS variables, dark mode, cascade layers, and checking a restyle changes no pixels.
---

Follow this skill when adding, editing or reviewing styles of AuthUI pages.

AuthUI is themed by tenants. The portal's design page writes CSS variables (`portal/src/model/themeAuthFlowV2.ts`, e.g. `--primary-btn__bg-color`, `--secondary-btn__border-radius`, `--color-link`), and a tenant's custom CSS can override any variable a component declares. A style that bypasses these variables still renders, but no longer follows the tenant's theme, and nothing reports it.

## 1. Reuse an existing component before writing a new one

Look in `authui/src/authflowv2/components/` first. A text button is `.link-btn` (`link-button.css`); a bordered one is `.secondary-btn`; a notice is `.alert-message`.

When the existing component is close but not the same size, keep its class and change its variables in your own class, instead of restating its properties:

```css
/* Template: <button class="link-btn otp-alt-btn"> */
.otp-alt-btn {
  --link-btn-font-size: var(--typography-label-large-medium__font-size);
  --link-btn-line-height: var(--typography-label-large-medium__line-height);
  --link-btn-font-weight: var(--typography-label-large-medium__font-weight);

  /* Only what .link-btn does not do: layout. */
  display: flex;
  width: 100%;
}
```

A reused component brings its `:active` and `:disabled` styles. AuthUI disables every button while a form submits (`authflowv2/loading.ts`), so a disabled style shows on screen. If the design keeps the old look in those states, override the state's variable (`--link-btn-text-color--disabled: var(--link-btn-text-color)`), and say so to the user.

Do not restate the component's color, hover, active or disabled rules. A hand-written `color: var(--color-link)` plus `:hover` misses `:active`, `:disabled` and every `--link-btn-*` override a tenant set.

## 2. A new component declares its variables in `:root`

Follow `alert-message.css` and `link-button.css`:

- Declare `--<component>__<property>` in `:root` inside `@layer components`.
- Default each one to a token from `authui/src/authflowv2/base.css`: `--color-*`, `--typography-<style>__*`, `--border-radius-*`.
- The rules read only those variables.
- Dark mode changes the variables under `:root.dark`, never the rules.

```css
@layer components {
  :root {
    --otp-sms-fallback__bg-color: #eef4fe;
    --otp-sms-fallback__border-radius: var(--border-radius-rounded-large);
  }
  :root.dark {
    --otp-sms-fallback__bg-color: #1e2a40;
  }
  .otp-sms-fallback__notice {
    background-color: var(--otp-sms-fallback__bg-color);
    border-radius: var(--otp-sms-fallback__border-radius);
  }
}
```

## 3. Prefer tokens. A value off the scale is a design decision.

- Colors: `--color-*` (`--color-link`, `--color-neutral-*`, `--color-primary-theme-*`). A hex color in a rule does not follow the tenant's brand.
- Text: a `--typography-<style>__*` set (`label-large-medium` is 16px / 20px / 500). Use all five properties of one style together, and only when the element is set in that style. Do not borrow one property of an unrelated style because its value happens to match (a bold word in a description taking `--typography-title-medium__font-weight` because it is 500): that couples the element to a style it is not part of. Use a component variable with the value as its default instead.
- Radius: `--border-radius-*`. `em` tokens scale with the element's font size; check the computed value.
- Spacing: padding, margins and gaps use `rem` (`1.25rem`, not `20px`), so they follow the root font size. Older components also use `em`; leave them unless asked. `px` is only for what is not spacing: icon sizes, 1–3px alignment nudges (`vertical-align: -2px`), hit-area arithmetic, and values measured in JS.
- Font sizes and line heights use `rem`, like the `--typography-*` tokens. An off-scale size (`0.9375rem` for 15px) goes in a component variable, never `px`.

If the design uses a value no token has (15px text, a one-off tint), keep it as the default of a component variable as in section 2, so tenants can still override it. Do not silently snap it to the nearest token: that changes the design, which is the designer's call.

## 4. Cascade layers

- Component rules go inside `@layer components`.
- Icon styles in `authui/src/authflowv2/icons/` are not in a layer, and unlayered rules beat layered ones, so a layered rule cannot override them. Do not work around that with an unlayered override. If an element should not look like a shared class (`.sso-icon.whatsapp-icon` turns gray in dark mode), do not give it that class: give it its own class inside the layer (`.otp-channel__icon--whatsapp` sets its own `background`).
- Before keeping any rule, check that an element it targets is still rendered. A rule for icons inside a button whose icons were removed from the template is dead.
- Within the layer, a later import in `components.css` wins at equal specificity. A modifier class that overrides a reused component must be in a file imported after that component's file.

## 5. Name the file after what it styles

A class belongs in the file of its component. Page-wide styles of one screen do not go into the file of one of its parts.

## 6. A restyle that should not change the look: prove it

When refactoring styles (reusing a component, moving values into variables), compare computed styles before and after, not only screenshots:

1. Build AuthUI (`cd authui && npm run build`), start the server, and open the page in light and dark mode (`emulate` `colorScheme`, then reload).
2. In the page, record `getComputedStyle` of every element you touch, plus its bounding rect, into `localStorage`.
3. Change the CSS, rebuild, reload, and diff against the stored values.

Expect zero differences, other than ones you can name and that do not render (a 0px border changing style). Report any other difference to the user as a visible change.

A page at rest does not show state styles. Also compare each touched button with `disabled` set (`el.disabled = true`, read `getComputedStyle(el).color`, set it back), and name the `:hover` and `:active` colors before and after.

`npm run build` deletes `resources/authgear/generated/.gitkeep`; restore it with `git checkout`.

## 7. Before each commit

No git hook runs these, so run them yourself (see "Before every commit" in `AGENTS.md`):

- `make -C authui fmt`, then `make -C authui lint` (typecheck, eslint, stylelint, prettier).
- If templates or `translation.json` under `resources/authgear/` changed: `make sort-translations`, then `go run ./devtools/translationlinter`, `go run ./devtools/gotemplatelinter --ignore-rule translation-key ./resources/authgear/templates/en/web/authflowv2` and `make lint-translation-keys`. CI runs these only in the Go job.

Commit only when they pass.
