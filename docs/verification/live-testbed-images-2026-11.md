# Prebuilt test bed images, live results, November 2026

On 28.11.2026, the [live-test tool](../operations/live-tests.md) on an Apple Silicon Mac (OrbStack, Docker 29.8.2, Compose 5.5.0, `gh` 2.105.0, signed in) used the mock and router images that `main` published at 1f83eac ([Test bed images](../operations/live-tests-internals.md#test-bed-images)). The image digest cache in the shared state directory started empty, with no test bed image in Docker. A logging wrapper on `PATH` recorded every `docker` and `gh` call the tool made.

| Step | Result | Time |
| --- | --- | --- |
| Pull and verification: `up` with an empty digest cache | passed: both `in-KEY` tags pulled, `gh attestation verify` passed for both digests, both digests cached, Compose ran `ghcr.io/toolspell/tfsaz-live-mock@sha256:ddda4663…` and `ghcr.io/toolspell/tfsaz-live-router@sha256:75956d40…` | 18 s |
| Restart: `services down`, then `up` | failed on main: the host route of the bed subnet stays about 0.3 s after `down`, and `up` reported it as a subnet conflict. Passed with the fix in #182, three times in a row | about 1 s each |
| Warm offline start: the same restart with `gh` blocked by the wrapper | passed: no `gh` call, no `docker pull`, no `docker build`; the cached digests started as they were | about 1 s |
| Changed-input local build: a comment added to `live-tests/router/entrypoint.sh` | passed: the router's new key had no published image (the pull failed), so `tfsaz-live-local/router:in-f68f41b2…` was built from the staged context and Compose ran its image ID. The mock stayed on its cached verified digest | 5 s with warm layers |
| `down` | passed: containers and network removed, slot released, images kept | under 1 s |
| Orphan `prune`: services started from a throwaway worktree, which was then deleted | passed: `status` reported the orphaned instance, `prune` removed its containers and network and freed the slot | |
| Minimum Compose version: Compose 2.20.3 side by side (release binary, SHA-256 checked, in a temporary `DOCKER_CONFIG`) | `up` and `down` passed; `services status` failed, because Compose 2.20 accepts only `table` and `json` for `ps --format` (#183). The gap predates the test bed images | |

Cleanup: every instance down, the throwaway worktree and its slot removed, the test bed images removed by exact reference with the commands in [Remove the test bed images](../operations/live-tests.md#remove-the-test-bed-images) (which listed exactly the images the test created), the digest cache, the temporary Compose configuration and the logging wrapper deleted. CoreDNS stayed, as it was present before.

Not covered: a host without network access (the warm start was checked by the calls the tool made, not by unplugging the network), an `amd64` engine, and Linux or Windows hosts.
