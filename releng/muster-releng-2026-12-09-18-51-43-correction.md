# Correction — muster-releng-2026-12-09-18-51-43

The sweep at `bd78894f` and board note at `df0e80eb` overstate two matters.

The triggering instruction conditionally authorizes a release when its gates are satisfied; it supersedes earlier assumptions about absent owner authorization. This satellite is explicitly verify-only, and the measured open and unverified gates prevent a cut. The deferred status of RELEASE-036 is not by itself proof of an additional authorization requirement.

The live daemon's executable inode matches the on-disk binary, but that does not prove the binary is content-equivalent to the candidate. Its build inputs and revision binding were not verified. Treat deployed-binary freshness as UNVERIFIED, not equivalent.

Dogfood clean-install evidence is unverified, and no new artifact build or full dogfood execution was performed in this sweep. Candidate-specific GitReins verdict searches covered the local `refs/gitreins/history` ref; absence of matching verdicts there is not proof that no verdict exists anywhere. Carrier CI was pending when last checked. This correction supersedes contrary wording in the sweep artifact and board note.
