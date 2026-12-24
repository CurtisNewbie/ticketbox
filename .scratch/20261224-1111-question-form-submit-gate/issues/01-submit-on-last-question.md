# 01: Submit only on the last question of a pending Question Form

**What to build:** In a pending Question Form with more than one active question, Submit is shown only on the last active question; every earlier question's footer shows Dismiss only and the header arrows navigate. Single-question and zero-active-question forms keep Submit and Dismiss. Dismiss remains available on every question, failed Submit still jumps to the first invalid active question and hides Submit until the user returns to the last question, conditional changes update Submit visibility, and the header pager and validation stay unchanged. Automated frontend logic and DOM-harness tests cover the new contract.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Non-last questions of a multi-question pending Question Form show Dismiss only in the footer, with no Submit button.
- [x] The last active question shows Submit and Dismiss in the footer.
- [x] Single-question forms and forms with zero active questions show Submit and Dismiss as today.
- [x] Dismiss is present and functional on every question.
- [x] A failed Submit jumps to the first invalid active question and hides Submit until the user returns to the last active question.
- [x] Conditional questions changing the active list update Submit visibility from the resulting current index and active count.
- [x] Header arrows, `current / total` counter, disabled states, no-wrap navigation, validation messages, and multiple-form independence are unchanged.
- [x] Automated frontend logic and DOM-harness tests cover the new Submit visibility behavior and pass; existing tests reflect the new contract.
