# Correction to muster-releng-2026-12-10-04-24-57

The report at dd06aa30 is retained for its bound digest. Read it together with these corrections:

The vulnerability-alerts API returned HTTP 404. This does not establish why, nor prove alerting is disabled. Coverage is unverified.

The ed3bb06f-to-307266f8 comparison excludes .coding-hermes, .gitreins, releng and docs. It establishes equality only for included paths; it does not prove the complete product or shipped documentation trees identical, or make a CI run an exact-candidate judgment.

The RELEASE-040 audit event claims nine first-attempt successes; the run-list query did not establish attempt numbers. Nine run conclusions were success, and first-attempt status is unverified. RELEASE-041's audit event claims each run pushed the same image; neither image digest identity nor each registry push was checked in this pass. Nine runs were observed on reported bookkeeping tips; elapsed workflow time is not billed runner time or demonstrated cost. The overlapping interval cited as three concurrent runs was not verified.

The main report's statements that the artifact and board carrier discharge the owed work were written before the board carrier existed. Artifact dd06aa30 and board carrier 6a3ae5c75709b8171eafd6cfa9b5c4271c6805e7 were subsequently pushed; their contents were read back. Evidence bindings beyond the appended RELEASE-036 note were not updated. Carrier CI remains independently pending or unverified as of this correction. The report's description of a guaranteed gate order was not independently re-measured; the listed items are distinct open findings or unverified evidence, not a proven execution order. No complete owner-authorization census was performed.

Both carrier commit hooks ran go build and passed; no release-package build was performed. No tag or release was created. Decision remains NO CUT.
