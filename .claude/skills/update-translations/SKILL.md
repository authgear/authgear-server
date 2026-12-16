---
name: update-translations
description: Add, rename or reword a user-facing string of an AuthUI page (resources/authgear/templates/en/translation.json) and produce its translations. Use when a template or handler needs a new `v2.*` translation key, or an existing one changes. For email templates and email subjects, use update-email-templates instead.
---

# Update Translations

`resources/authgear/templates/en/translation.json` is the source. The other languages are generated from it, never written by hand: the generator keeps each language's wording and punctuation consistent, and `make lint` rejects a key that is missing from any language.

## Workflow

1. Edit `en/translation.json` only, and the template or code that uses the key.
   - Name the key after its neighbours: `v2.page.<page>.default.<name>`.
   - Double every apostrophe in a value (`it''s`), as the existing values do.
2. Commit the `en` change with the code that uses it. `make lint` fails on this commit until step 3, because the translation linter wants every key in every language. That is expected.
3. Generate the other languages, in a separate commit (`chore: Generate translations for <page>`):
   - **New key:** `make -C scripts/python generate-translations`. It uses the `claude` CLI, so you must be logged in. If it reports that you are not, stop and ask the user to run `! claude login`. Do not write translations yourself instead.
   - **Changed wording:** `make translation-json-del-key KEY=<key>` removes the key from every other language, then run `generate-translations`. Repeat the first command per key.
   - **No change in wording** (only a variable or other non-prose part): replace the value directly in every other language, and say so in the commit message.
   - `generate-translations` also runs `make sort-translations`. Run the sort yourself after a manual replacement.
4. Check the result, and fix every problem before committing:
   - `go run ./devtools/translationlinter` checks each language's punctuation (quotation marks, full-width marks in Chinese and Japanese, French no-break spaces, Spanish ¿ ¡, the Greek question mark) and broken text such as `sesi??n`.
   - `make check-spell-translations` and `make lint`.
   - `git status`: the translation commit changes only `resources/authgear/templates/<language>/translation.json`.

## Commit Boundaries (Required)

- Commit 1: the `en` string with the code that uses it.
- Commit 2: the generated translations of every other language, and nothing else.

Email templates and subjects have their own flow with generated `.mjml` and `.html` files: use `update-email-templates`.
