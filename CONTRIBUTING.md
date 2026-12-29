# Contributing to gcp

Thanks for helping! gcp is what every Google Cloud package for BinX is built on: credentials, tokens and calls.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the smallest example, `binx --version`, the failure's message and fields). Search the issues first; it may already be there. A security problem (a secret in a message, a token sent to the wrong server, a crash or endless memory on a hostile file or answer) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/gcp/security/advisories/new) form, never a public issue. **Never put a key, a token or a credentials file in an issue.**

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests and requires every line of the package to run. Format with `binx fmt`, and say what changed in the README.

Three rules come before all others. **A test never reaches Google**: the servers are functions in the tests, and `test.sh` sends whatever was forgotten to a proxy where nobody listens. Begin each test with `pretend.clean()`, and prepare the answers *before* the session: a session keeps its tokens in a process of its own, which only knows the pretend answers that were there when it began. **A secret goes only to a server that was checked** (`core/addresses.bx`), and never into a message. And **nothing from outside may go on for ever or fill the memory**: what can grow has a limit, and the limit is a setting.

- **Where things go**: `core/` has the names, settings, failures and addresses. `credentials/` and `federation/` have a file for each kind of credentials, `tokens/` keeps what they give, `calls/` uses it. `gcp.bx` is only the door.
- **Another kind of credentials** is a type that implements `Source` (tokens/source.bx), a case in `core/kinds.bx` and a line in `credentials/reading.bx`.
- **Services** (Storage, Pub/Sub...) have packages of their own. Here is only what all of them need.
- **A change that touches speed** comes with the numbers of `bench/run.sh` before and after.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
