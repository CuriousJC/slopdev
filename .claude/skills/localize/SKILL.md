---
name: localize
description: Editing slopdev wording, language catalogs, font coverage or localizer batches.
---

# Words and localization

Start with `docs/copy-bank.md` for tone. The English catalog in `data/lang/en/ui.json` owns displayed text. Keep stable keys independent of translated labels. Keep format arguments and their types aligned. Add locale directories under `data/lang` with the same filename. Missing values fall back to English. Check glyph coverage before enabling a script. Spanish is a draft awaiting review.

For a requested exchange, read the localizer folder's README and follow its requests and returns protocol. Use a fresh `slopdev-<locale>-<number>` identifier. Include the English subset, glossary, UI context, relevant review crops, character constraints and joke intent. Define slop-token as currency, Operations as the studio view and Marketing as a player action. Keep blind review answers separate. Only send with authorization.

Compare returned IDs, placeholders, word choice and casing against the request. Run `go test ./data ./internal/game`. Use the screens skill to check fit at runtime, switching languages in a profile and at the title. Verify other profiles retain their preferences. Record review status and remaining issues locally. Leave unrelated exchanges alone.
