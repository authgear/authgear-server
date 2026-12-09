import collections
import concurrent.futures
import os
import re
import subprocess
import json
import json_repair
import regex
import logging

logging.basicConfig(
    level=logging.INFO, format="%(asctime)s - %(levelname)s - %(message)s"
)

LOCALE_DICT = {
    "zh-HK": {"name": "Traditional Chinese", "cldr": "zh-Hant-HK"},
    "zh-TW": {"name": "Traditional Chinese", "cldr": "zh-Hant"},
    "zh-CN": {"name": "Simplified Chinese", "cldr": "zh-Hans"},
    "ko": {"name": "Korean"},
    "ja": {"name": "Japanese"},
    "vi": {"name": "Vietnamese"},
    "th": {"name": "Thai"},
    "ms": {"name": "Malay"},
    "fil": {"name": "Filipino"},
    "id": {"name": "Indonesian"},
    # "en-GB": {"name": "British English", "base_language": "en"},
    # "en-US": {"name": "American English", "base_language": "en"},
    "en": {"name": "English"},
    "fr": {"name": "French"},
    "es": {"name": "Spanish"},
    "es-ES": {"name": "European Spanish", "cldr": "es"},
    "es-419": {"name": "Latin American Spanish"},
    "it": {"name": "Italian"},
    "pt": {"name": "Portuguese"},
    "pt-PT": {"name": "European Portuguese"},
    "pt-BR": {"name": "Brazilian Portuguese", "cldr": "pt"},
    "de": {"name": "German"},
    "pl": {"name": "Polish"},
    "nl": {"name": "Dutch"},
    "el": {"name": "Greek"},
}

# Punctuation each language writes differently from English. Keep in sync
# with devtools/translationlinter/punctuation.go, which checks the result.
PUNCTUATION_RULES = {
    "zh-HK": "Use full-width punctuation (，。！？：；（）) in Chinese text. Quote with 「」, and 『』 inside 「」.",
    "zh-TW": "Use full-width punctuation (，。！？：；（）) in Chinese text. Quote with 「」, and 『』 inside 「」.",
    "zh-CN": "Use full-width punctuation (，。！？：；（）) in Chinese text. Quote with “”.",
    "ja": "Use Japanese punctuation (、。！？：（）) in Japanese text. Quote with 「」, and 『』 inside 「」.",
    "ko": "Quote with “”.",
    "vi": "Quote with “”.",
    "th": "Quote with “”.",
    "ms": "Quote with “”.",
    "fil": "Quote with “”.",
    "id": "Quote with “”.",
    "en": "Quote with “”.",
    "fr": "Quote with « ». Put a space inside « » and before ; ! ? and :.",
    "es": "Open every question with ¿ and every exclamation with ¡. Quote with “”.",
    "es-ES": "Open every question with ¿ and every exclamation with ¡. Quote with “”.",
    "es-419": "Open every question with ¿ and every exclamation with ¡. Quote with “”.",
    "it": "Quote with « ».",
    "pt": "Quote with “”.",
    "pt-PT": "Quote with « ».",
    "pt-BR": "Quote with “”.",
    "de": "Quote with „“.",
    "pl": "Quote with „”.",
    "nl": "Quote with ‘’.",
    "el": "Use ; as the question mark, not ?. Quote with « ».",
}

# Markup and template actions whose characters are not prose punctuation.
NON_PROSE = re.compile(
    r"<[^>]*>|\{\{.*?\}\}|&[A-Za-z]+;|&#\d+;|[a-z][a-z0-9+.-]*://\S*", re.S
)
NBSP = "\u00a0"
NNBSP = "\u202f"
SPACE = "[ \u00a0\u202f]?"


def fix_french_spacing(value):
    # A model rarely writes no-break spaces, so set them here: U+202F before
    # ; ! ?, U+00A0 before : and inside « ». Markup is swapped for
    # placeholders first, so "{{ template "app.name" }} :" is fixed too.
    kept = []

    def keep(m):
        kept.append(m.group(0))
        return f"\ue000{len(kept) - 1}\ue001"

    text = NON_PROSE.sub(keep, value)
    text = re.sub(r"(?<=[^\s;!?:])" + SPACE + r"([;!?])", NNBSP + r"\1", text)
    text = re.sub(r"(?<=[^\s\d;!?:])" + SPACE + r":", NBSP + ":", text)
    text = re.sub("«" + SPACE, "«" + NBSP, text)
    text = re.sub(SPACE + "»", NBSP + "»", text)
    return re.sub("\ue000(\\d+)\ue001", lambda m: kept[int(m.group(1))], text)


def fix_punctuation(locale, value):
    if isinstance(value, dict):
        return collections.OrderedDict(
            (k, fix_punctuation(locale, v)) for k, v in value.items()
        )
    if locale == "fr" and isinstance(value, str):
        return fix_french_spacing(value)
    return value


def find_missing_keys(default_translation, current_translation):
    def key_is_reserved(key):
        return key.startswith("language-")

    missing_keys = [
        key
        for key in default_translation.keys()
        if key not in current_translation and not key_is_reserved(key)
    ]
    return collections.OrderedDict(
        (key, default_translation[key]) for key in missing_keys
    )


def chunk_messages(
    messages: dict[str, str | dict[str, str]], chunk_size: int
) -> list[dict[str, str | dict[str, str]]]:
    keys = list(messages.keys())
    return [
        collections.OrderedDict((k, messages[k]) for k in keys[i : i + chunk_size])
        for i in range(0, len(keys), chunk_size)
    ]


def auto_translate(messages: dict[str, str | dict[str, str]], locale, chunk_size):
    if len(messages.keys()) == 0:
        return {}

    chunks = chunk_messages(messages, chunk_size)
    translated_messages = collections.OrderedDict()

    for idx, chunk in enumerate(chunks):
        logging.info(
            f"{locale} | Starting translation of chunk {idx + 1}/{len(chunks)}"
        )
        locale_info = LOCALE_DICT[locale]

        prompt = f"""
    - translate the values in the JSON from English into {locale_info["name"]}({locale}).
    - Don't translate the phrase "Passkey", keep it as is.
    - Return only the JSON and nothing else
    - Escape astrophes (') with double astrophes ('')
    - Keep HTML tags, their attributes, {{{{ }}}} template actions, {{placeholders}} and URLs exactly as in English, including their ASCII quotes.
    - Punctuation in the translated text: {PUNCTUATION_RULES[locale]}
    """

        full_prompt = f"{prompt}\n\n{json.dumps(chunk, indent=2)}"
        # Use claude CLI so calls run against the user's Claude.ai subscription quota
        proc = subprocess.run(
            ["claude", "-p", full_prompt],
            capture_output=True,
            text=True,
            check=True,
        )
        result = proc.stdout

        logging.info(f"{locale} | Translation result: {result}")

        json_match = regex.search(r"{(?:[^{}]|(?R))*}", result)
        if not json_match:
            raise ValueError("Failed to extract JSON from translation result.")

        json_str = json_match.group()
        translated_chunk = json_repair.loads(json_str)
        translated_messages.update(
            (k, fix_punctuation(locale, v)) for k, v in translated_chunk.items()  # type: ignore
        )

        logging.info(
            f"{locale} | Finished translation of chunk {idx + 1}/{len(chunks)}"
        )

        yield translated_messages


def ensure_path_exists(path):
    directory = os.path.dirname(path)
    if not os.path.exists(directory):
        os.makedirs(directory)

    if not os.path.isfile(path):
        with open(path, "w"):
            pass


def apply_cldr_territories(locale, translation, cldr_localnames_path):
    cldr = LOCALE_DICT[locale].get("cldr", locale)
    with open(f"{cldr_localnames_path}/main/{cldr}/territories.json", "r") as file:
        data = json.load(file)

    alpha2_to_localized_name = data["main"][cldr]["localeDisplayNames"]["territories"]

    for maybe_alpha2, value in alpha2_to_localized_name.items():
        if re.match(r"^[A-Z]{2}$", maybe_alpha2):
            alpha2 = maybe_alpha2

            # Prefer the short name, except where it is an abbreviation
            if alpha2 not in ["GB", "US", "UN"]:
                short = f"{alpha2}-alt-short"
                if short in alpha2_to_localized_name:
                    value = alpha2_to_localized_name[short]

            translation[f"territory-{alpha2}"] = value

    return translation


def fix_translation_json(translation):
    for k, v in translation.items():
        if isinstance(v, str):
            # Fix escaped backslashes
            translation[k] = re.sub(r"\\{2}", r"\\", translation[k])

    return translation


def save_translation_file(
    locale, default_translation, updated_translation, filepath, cldr_localnames_path
):
    translation = apply_cldr_territories(
        locale, updated_translation, cldr_localnames_path
    )
    translation = fix_translation_json(updated_translation)
    translation = collections.OrderedDict(
        (k, translation[k]) for k in default_translation.keys() if k in translation
    )
    with open(filepath, "w") as file:
        json.dump(translation, file, indent=2, ensure_ascii=False)
        file.write("\n")


def update_translation(
    locale: str,
    default_translation_file: str,
    locale_translation_file: str,
    chunk_size,
    cldr_localnames_path,
):
    logging.info(f"{locale} | Updating {locale_translation_file} with latest keys.")

    with open(default_translation_file, "r") as file:
        default_translation = json.load(file, object_pairs_hook=collections.OrderedDict)

    # Create locale translation file if it doesn't exist
    ensure_path_exists(locale_translation_file)

    with open(locale_translation_file, "r") as file:
        try:
            locale_translation = json.load(
                file, object_pairs_hook=collections.OrderedDict
            )
        except json.JSONDecodeError:
            locale_translation = collections.OrderedDict()

    missing_keys = find_missing_keys(default_translation, locale_translation)

    logging.info(
        f"{locale} | Found {len(missing_keys)} missing keys in {locale_translation_file}."
    )

    for translated_messages in auto_translate(
        messages=missing_keys, locale=locale, chunk_size=chunk_size
    ):
        locale_translation.update(translated_messages)

    # Insert default translation for reserved keys (e.g. language-*)
    upodated_translation = default_translation.copy()
    upodated_translation.update(locale_translation)
    save_translation_file(
        locale,
        default_translation,
        upodated_translation,
        locale_translation_file,
        cldr_localnames_path,
    )

    logging.info(f"{locale} | Updated {locale_translation_file} with latest keys.")


def make_update_locale_fn(cldr_localnames_path, chunk_size):
    def update_locale(locale):
        try:
            locale_info = LOCALE_DICT[locale]
            logging.info(
                f'{locale} | Starting translation for {locale} ({locale_info["name"]})'
            )

            default_locale = locale_info.get("base_language", "en")

            # HTML template translation
            update_translation(
                locale=locale,
                default_translation_file=f"../../resources/authgear/templates/{default_locale}/translation.json",
                locale_translation_file=f"../../resources/authgear/templates/{locale}/translation.json",
                chunk_size=chunk_size,
                cldr_localnames_path=cldr_localnames_path,
            )

            # Email / SMS template translation
            update_translation(
                locale=locale,
                default_translation_file=f"../../resources/authgear/templates/{default_locale}/messages/translation.json",
                locale_translation_file=f"../../resources/authgear/templates/{locale}/messages/translation.json",
                chunk_size=chunk_size,
                cldr_localnames_path=cldr_localnames_path,
            )

            logging.info(
                f'{locale} | Finished translation for {locale} ({locale_info["name"]})'
            )
        except Exception as e:
            logging.error(f"{locale} | Failed to update translations for {locale}: {e}")

    return update_locale


if __name__ == "__main__":
    max_workers = 2
    chunk_size = 10
    locales = [locale for locale in LOCALE_DICT.keys()]

    cldr_localnames_path = "../npm/node_modules/cldr-localenames-modern"

    with concurrent.futures.ThreadPoolExecutor(max_workers=max_workers) as executor:
        executor.map(make_update_locale_fn(cldr_localnames_path, chunk_size), locales)
