# gcp

What every Google Cloud package for [BinX](https://binx-lang.org) needs, written in BinX: finding credentials as Google's own libraries do, keeping their tokens fresh, and calling Google's APIs with retries, failures you can match on, long lists, long work, uploads, downloads and tracing.

```
import gcp

type Secrets {
  totalSize: Int = 0
}

fn main() -> ! {
  let session = gcp.session()                           // the credentials of this computer or server
  let secrets = session.service(gcp.SecretManager)
  let project = session.project()

  let all: Secrets = secrets.get(gcp.path('/v1/projects/{project}/secrets', {"project": project})?)
  print("{project} has {all.totalSize} secrets")
}
```

**It hasn't been tried against the real Google Cloud yet.** It was written from Google's public documentation, and its tests talk to pretend servers. If something behaves differently with a real account, please open an issue.

## Contents

- [Compared with Go and Rust](#compared-with-go-and-rust)
- [Installing](#installing)
- [Sessions](#sessions)
- [Where credentials come from](#where-credentials-come-from)
- [Files from somebody else](#files-from-somebody-else)
- [Workload identity federation](#workload-identity-federation)
- [Tokens](#tokens)
- [Acting as another account](#acting-as-another-account)
- [Calling a service](#calling-a-service)
- [Failures](#failures) and [trying again](#trying-again)
- [Lists](#lists), [long work](#long-work), [uploads](#uploads), [downloads](#downloads)
- [Other addresses](#other-addresses)
- [Who calls me?](#who-calls-me)
- [Tracing](#tracing)
- [Settings](#settings)
- [Limits](#limits)
- [Speed](#speed)
- [Tests](#tests)

## Compared with Go and Rust

Go's column is `cloud.google.com/go/auth`, `golang.org/x/oauth2/google`, `google.golang.org/api` and `gax-go`; Rust's is `google-cloud-auth` and `google-cloud-gax`. As of December 2026.

| | gcp | Go | Rust |
|---|---|---|---|
| **Credentials** | | | |
| Application Default Credentials, in Google's order | yes | yes | yes |
| Service account key, exchanged for a token | yes | yes | no: self-signed only |
| Service account key, self-signed token (scopes or audience) | yes | yes | yes |
| Domain-wide delegation (`subject`) | yes | yes | no |
| A user's refresh token, a workforce user's | yes | yes | yes |
| Metadata server (Compute Engine, GKE, Cloud Run) | yes | yes | yes |
| Workload identity federation: file, URL, program, Amazon | yes | yes | yes |
| ... with an X.509 certificate | yes | yes | no |
| Federation with a function of yours | yes | yes | yes |
| Impersonated service accounts, with accounts in between | yes | yes | yes |
| Google Distributed Cloud's service accounts | yes | yes | yes |
| API keys, no credentials, a token you have, a source of your own | yes | yes | yes |
| Tokens that may do less (Credential Access Boundary) | yes | yes | no |
| ID tokens: getting them | yes | yes | yes |
| ID tokens: checking them, and IAP's | yes | yes | not IAP's |
| Signing as the account, here or through IAM | yes | no | yes |
| Quota project, universe domain | yes | yes | yes |
| The kind of a credentials file must be said | yes | yes | no |
| Files, addresses and programs of a federation file refused unless allowed | yes | no | no |
| Reading an OAuth client's file | yes | yes | no |
| The sign-in of a person (browser, PKCE) | package `oauth` | yes | no |
| Tokens tied to a certificate or machine (S2A, ALTS, enterprise certificates) | [no](#limits) | yes | no |
| Regional access boundaries (Google hasn't finished them) | yes, off | yes, off | not in a normal build |
| **Tokens** | | | |
| Kept, renewed before the end without anybody waiting | yes | yes | yes |
| One request, however many processes ask | yes | yes | yes |
| A token that was taken back is replaced at once (401) | yes | no | no |
| **Calls** | | | |
| Backoff with jitter, `Retry-After`, `RetryInfo` | yes | yes | yes |
| Only what is safe to repeat is repeated | yes | yes | yes |
| Limits of tries and time, budgets and breakers | yes | tries and time | yes |
| Google's errors with code, reason and details | yes | yes | yes |
| Lists by page | yes | yes | yes |
| Long-running operations | yes | yes | yes |
| Resumable upload, checked with CRC32C | yes | yes | in `google-cloud-storage` |
| ... that another program goes on with | yes | no | no |
| Streamed download that goes on after a cut, checked | yes | in `cloud.google.com/go/storage` | in `google-cloud-storage` |
| `fields`, request reason, quota user, etags | yes | yes | partly |
| Emulators, regional addresses, Private Service Connect | yes | address only | address only |
| Client certificate (mTLS) from files | yes | yes | no |
| Names checked before they go in a path | yes | yes | yes |
| Tracing | yes | yes | yes |
| gRPC | package `grpc`, with `session.headers()` | yes | yes |

## Installing

```sh
binx add github.com/binx-packages/gcp
```

It reaches the network, the files with credentials, the environment, and other programs (only for federation files that name one). `binx.json` has to allow it:

```json
"permissions": {
  "gcp": ["network", "files", "environment", "programs"],
  "aws": ["network", "files", "environment"],
  "jwks": ["network"]
}
```

Google's services (Storage, Pub/Sub...) belong in packages of their own that are built on this one, as `s3` and `sqs` are on `aws`: a program that only sends a message doesn't bring the rest. Until a service has a package, this one calls it.

## Sessions

A session is credentials with their fresh tokens. Make one when the program starts: every process can use it, copies are cheap, and they share the tokens.

| Function | Gives |
|---|---|
| `gcp.session()` | The credentials of this computer or server (see below). `Unauthorized` when there are none: a program without them fails when it starts. |
| `gcp.session_with(settings)` | The same with [settings](#settings). |
| `gcp.session_from(file, gcp.ServiceAccount, settings)` | A credentials file, of the kind you expect. |
| `gcp.session_from_json(text, kind, settings)` | The same, from its text. |
| `gcp.session_on_google("default", settings)` | The account of the Google machine that this runs on, or another one of its accounts by email. |
| `gcp.session_from_elsewhere(audience, kind, from, settings)` | [Federation](#workload-identity-federation) without a file. |
| `gcp.session_with_key(key, settings)` | An API key, for the services that take one. |
| `gcp.session_with_token(text, settings)` | A token that you have. |
| `gcp.session_from_function(make, settings)` | Tokens from a function of yours, called when a new one is needed. |
| `gcp.session_from_source(own, settings)` | A type of yours that implements `gcp.Source`. |
| `gcp.session_without_credentials(settings)` | Nobody, for emulators and public data. |

| On a session | |
|---|---|
| `s.token()`, `s.id_token(audience)` | A [token](#tokens) that's good now. |
| `s.headers()`, `s.headers_after(refused)` | The headers for a client of another kind, gRPC for one. Ask before each request. `headers_after` gives them with a new token, after a 401. |
| `s.headers_for(address)` | The same for one address: it matters only with `allowed_locations`. |
| `s.project()`, `s.email()` | The project; the service account's address. |
| `s.sign(data)` | A signature (RS256) as the service account, with its key or through IAM. |
| `s.acting_as(email)`, `s.acting_through(accounts, email)`, `s.downscoped(rules)` | [Other rights](#acting-as-another-account). |
| `s.with_scopes(scopes)`, `s.with_quota_project(project)`, `s.with_retries(policy)`, `s.traced(start, end)` | The same session with something else. |
| `s.service(gcp.Storage)`, `s.cloud_run(address)`, `s.own_service(address, audience)` | A [service](#calling-a-service). |
| `s.close()` | Ends the process that keeps the tokens. Only for a program that makes many sessions. |

`gcp.on_google()` says whether the program runs on one of Google's machines, and `gcp.machine("instance/zone")` what that machine knows.

## Where credentials come from

`gcp.session()` looks in Google's order. The first that is there is used; when it's there and not good, that's a failure, not a silent step to the next.

1. The file that `GOOGLE_APPLICATION_CREDENTIALS` names.
2. The one of `gcloud auth application-default login` (in `~/.config/gcloud`, or `CLOUDSDK_CONFIG`).
3. The metadata server of Google's machines. `NO_GCE_CHECK=true` skips it, `GCE_METADATA_HOST` moves it.

The project is the first of: `Settings(project:)`, `GOOGLE_CLOUD_PROJECT`, the credentials file, gcloud's configuration, the machine. The project that pays is `Settings(quota_project:)`, `GOOGLE_CLOUD_QUOTA_PROJECT`, or the file's.

| `gcp.Kind` | |
|---|---|
| `ServiceAccount` | A program's own account, with a private key. With `Settings(self_signed: true)` the key signs the token itself: a request less, and no server to depend on. |
| `AuthorizedUser` | A person, from `gcloud auth application-default login`. |
| `ExternalAccount` | [Federation](#workload-identity-federation). |
| `ExternalAccountUser` | A person of a workforce pool. |
| `ImpersonatedServiceAccount` | An account that other credentials may act as. |
| `GdchServiceAccount` | Google Distributed Cloud, air-gapped. Its server goes in `Trust(hosts:)`, the certificate authority that the file names in `Trust(files:)`, the API in `Settings(audience:)`. |

## Files from somebody else

A credentials file is not only a secret, it's also a list of instructions: a federation file names a file to read, an address to ask or a program to run, and the address that gets what came out. Google's documentation warns about taking one from outside. Here:

- **You say the kind that you expect.** A file of another kind is refused.
- **Nothing that the file names is read, asked or run**, unless `Trust` lists it. The failure says what the file wants.
- **Secrets only go to Google's servers**, checked letter by letter, over https, and never after a redirect. Another server has to be in `Trust(hosts:)`.
- **Another universe** than `googleapis.com` has to be in the settings, in `GOOGLE_CLOUD_UNIVERSE_DOMAIN` or in `Trust(universes:)`.
- Files, answers and what a program writes have a largest size, and everything has a time limit.

```
let trust = gcp.Trust(files: ["/var/run/secrets/tokens/gcp"])
let session = gcp.session_from("from-the-shop.json", gcp.ExternalAccount, gcp.Settings(trust: trust))
```

`gcp.session()` trusts what its file names (`Trust(local: true)`), because whoever set up this computer put it there. A program still has to be allowed with `GOOGLE_EXTERNAL_ACCOUNT_ALLOW_EXECUTABLES=1`, as in Google's libraries.

## Workload identity federation

A program that runs somewhere else already has a token that says who it is. Google exchanges it for one of its own, and there's no key to keep. With the file that `gcloud iam workload-identity-pools create-cred-config` writes, it's `gcp.session()` or `gcp.session_from(...)`. Without a file:

```
let audience = "//iam.googleapis.com/projects/123/locations/global/workloadIdentityPools/shop/providers/github"

// Any token, from a function of yours.
let session = gcp.session_from_elsewhere(audience, gcp.JwtToken, gcp.FromFunction(github_token), gcp.Settings())

// An Amazon role, with the package aws.
let session = gcp.session_from_elsewhere(audience, gcp.AmazonRequest, gcp.FromAmazon(aws.session()?), gcp.Settings())
```

The kinds of tokens are `gcp.JwtToken`, `IdToken`, `Saml2Token`, `AmazonRequest` and `CertificateToken`.

## Tokens

```
let token = session.token()
print("good for {token.seconds_left() ?? 0} seconds")
```

A session keeps its tokens in one process of its own. A new one is fetched 225 seconds before the old one ends, once for everybody, and nobody waits for it: until then the old one is used, also when fetching fails. After a failure, there's a second of rest before the next try, and everybody gets the same failure meanwhile. A call that Google answers with 401 gets one new token and is sent again.

`token.text`, keys and refresh tokens are [`#[Sensitive]`](https://binx-lang.org/docs/attributes): logs and `json.encode` write `[hidden]`. Failures don't contain them either, also when a server repeats them in its answer.

`gcp.Scope` has the usual scopes (`gcp.StorageReadOnly`, `gcp.SheetsAccess`...), and `gcp.OwnScope("https://...")` any other. Without any it's `CloudPlatform`, where IAM alone decides.

## Acting as another account

```
// Another service account, which these credentials may act as ("Service Account Token Creator").
let reports = session.acting_as("reports@montreal-shop.iam.gserviceaccount.com")

// A person of your organization: domain-wide delegation, for Gmail, Calendar and Drive.
let settings = gcp.Settings(subject: "ana@montreal-shop.example.com", scopes: [gcp.CalendarAccess])
let calendar = gcp.session_from("shop.json", gcp.ServiceAccount, settings)

// A token that may do less, to give to somebody else.
let rule = gcp.Allowed("menus-montreal", ["roles/storage.objectViewer"], only_under: "public/")
let less = session.downscoped([rule])?.token()
```

## Calling a service

`session.service(gcp.Storage)` is one of Google's services, by a name that the editor completes; `gcp.OwnApi("videointelligence")` any other. The paths are those of the service's REST documentation.

```
let secrets = session.service(gcp.SecretManager)

let one: Secret = secrets.get(path)                 // the answer's JSON as a type of yours
let made: Secret = secrets.post(path, NewSecret())  // also put and patch
secrets.delete(path)

let r = (                                           // or with everything
  secrets
  .request(gcp.Get, path)
  .query("filter", "labels.city=montreal")
  .fields("secrets(name,etag)")
  .timeout(5_000)
  .send()
)
```

**Put names in a path with `gcp.path`**: `gcp.path('/storage/v1/b/{bucket}/o/{name}', {"bucket": b, "name": n})`. It escapes them, and refuses an empty one or `..`, so a name that a visitor chose can't lead to something else. `{+name}` keeps the slashes, for whole names like `projects/123/secrets/db`.

| On a request | |
|---|---|
| `query(name, value)`, `header(name, value)` | One more |
| `json(value)`, `text(body, type)`, `bytes(body, type)` | What is sent |
| `fields(names)` | Only these fields in the answer |
| `if_match(etag)`, `if_none_match(etag)` | Only when it's (not) this version. `gcp.is_unchanged(e)` recognizes "it's still the same" |
| `reason(text)`, `quota_user(who)` | For the audit log; for limits per person |
| `safe_to_repeat()` | A POST or PATCH that may be tried again |
| `timeout(ms)`, `tries(n)` | Other limits for this call |
| `send()`, `read()`, `start()`, `pages()`, `attempt()` | The answer; as a type; as [long work](#long-work); as a [list](#lists); after one try |

## Failures

What Google says becomes one of BinX's kinds, the same for every service:

| Kind | Google's codes |
|---|---|
| `NotFound` | `NOT_FOUND`, 404, 410 |
| `Invalid` | `INVALID_ARGUMENT`, `OUT_OF_RANGE`, other 4xx |
| `Unauthorized` | `UNAUTHENTICATED`, 401 |
| `Forbidden` | `PERMISSION_DENIED`, 403 |
| `Conflict` | `ALREADY_EXISTS`, `ABORTED`, `FAILED_PRECONDITION`, 409, 412 |
| `Unavailable` | `UNAVAILABLE`, `RESOURCE_EXHAUSTED`, `DEADLINE_EXCEEDED`, `INTERNAL`, 408, 429, 5xx, no answer |
| `Failed` | `CANCELLED`, `DATA_LOSS`, `UNIMPLEMENTED`, and answers that make no sense |

```
let one: Secret = secrets.get(path) catch NotFound {
  Secret("none")
} catch Forbidden(e) {
  print("ask for the role: {e.fields["reason"] ?? ""}")
  return
}
```

`gcp.status(e)` gives Google's own word (`gcp.StatusAborted`...), and `e.fields` has `code`, `status`, `reason`, `domain`, `request_id` and what the details say. `gcp.needs_login(e)` is true when a person has to sign in again.

## Trying again

What can work later is tried 5 times in all: after half a second, then twice as long each time, with chance in it, for at most two minutes. When Google says how long to wait (`Retry-After`, `RetryInfo`), it's that long, up to a minute. **POST and PATCH are sent once**, unless you say that twice is fine: `.safe_to_repeat()`.

The numbers are [settings](#settings). `session.with_retries(policy)` takes any policy of the package [retry](https://github.com/binx-packages/retry), with a budget or a breaker.

## Lists

```
var pages = secrets.pages(path).size(500)
while true {
  let page: Secrets? = pages.next()
  match page {
    some(p) -> show(p)
    none -> break
  }
}
```

`max_results(n)` is the size for Storage, Compute and BigQuery. `mark()` is where the next page begins, and `starting_at(mark)` goes on from there, also in another program. After a failure, `next()` asks for the same page again. `at_most(pages)` ends a list that never does (100,000).

## Long work

```
let work = run.request(gcp.Post, path).json(service).start()
let made: Shop = work.within(600_000).wait()
```

`wait()` asks after 1 second, then less and less often, up to every 30 (`every(first, longest)`), for at most an hour (`within(ms)`). `finish()` gives a `Progress` instead of a type, `progress()` asks once, `notice(f)` hears of each answer, `cancel()` and `forget()` do what they say. `service.operation(path)` goes on with work that began before. It reads the usual operations and those of Compute and Cloud SQL.

## Uploads

```
let made: Object = (
  storage
  .upload('/upload/storage/v1/b/menus-montreal/o')
  .query("name", "hiver/carte.pdf")
  .kind("application/pdf")
  .file("carte.pdf")
  .read()
)
```

What is larger than a piece (8 MB, `piece_size(bytes)`) goes in pieces, and after a cut it goes on from what Google has. Only one piece is in memory. The data comes from `file(path)`, `data(bytes)` or `pieces(next)`, for what has no known size. `about(value)` adds JSON about it, `progress(f)` tells how far it is. When Google answers with a CRC32C, it's compared.

`on_session(save)` gives the address of the upload when it begins. With it, another program goes on within a week: `.resume(address)`; `.cancel(address)` ends it. Keep that address like a password: it needs no other.

## Downloads

```
let got = storage.download(path).save("carte.pdf")   // through carte.pdf.part: a whole file or none
let small = storage.download(path).bytes()           // in memory

let copy = fs.create("copy.pdf")
storage.download(path).each_part(fn(data) => copy.write_block(data))   // a part at a time, for a function of yours
```

A cut download goes on where it stopped, with the same version of the file. `from_byte(n)` and `to_byte(n)` ask for a part, `progress(f)` tells how far it is. The answer says the size, type, etag and generation, and in `checked` whether the CRC32C was there and right. A wrong one is a failure.

## Other addresses

| | |
|---|---|
| An emulator | `STORAGE_EMULATOR_HOST`, `PUBSUB_EMULATOR_HOST`, `FIRESTORE_EMULATOR_HOST`, `DATASTORE_EMULATOR_HOST`, `BIGTABLE_EMULATOR_HOST`, `SPANNER_EMULATOR_HOST`, or `service.emulator("localhost:9199")`. It never gets credentials. |
| One region | `service.in_region("northamerica-northeast1", gcp.Rep)`: `storage.northamerica-northeast1.rep.googleapis.com`. With `gcp.RegionFirst`: `northamerica-northeast1-aiplatform.googleapis.com`. |
| Private Service Connect | `service.private_connect("shop")`: `storage-shop.p.googleapis.com` |
| Your own proxy | `service.with_address("https://google.example.qc.ca")`. Tokens go there. |
| A service of yours on Cloud Run | `session.cloud_run("https://orders-abc123-nn.a.run.app")`, with an ID token for it. Behind IAP: `session.own_service(address, client_id)`. |
| Another universe | `Settings(universe: "example-cloud.goog")` |

## Who calls me?

The other side: a service that takes only calls it knows.

```
let guard = gcp.guard("https://orders-abc123-nn.a.run.app")   // your address, the audience
let caller: Caller = guard.verify(token)?.read()
```

It checks the signature with Google's published keys, the issuer, the audience and the time. `gcp.iap_guard(audience)` does the same for `x-goog-iap-jwt-assertion`. **Any Google account can make a token for your audience**: compare `email` too, as [examples/orders.bx](examples/orders.bx) does. For the sign-in of people, `gcp.client_file(path, settings)` reads the file of an OAuth client for the package [oauth](https://github.com/binx-packages/oauth).

## Tracing

```
let session = gcp.session()?.traced(start, end)
```

`start` gets names and values as OpenTelemetry calls them (`rpc.system`, `rpc.service`, `http.request.method`, `server.address`, `url.path`; never the query) and gives back a text of yours. `end` gets that text, and `http.response.status_code`, or `error.type`, `error.message` and `gcp.request_id`. That's the shape that the package `observe` has.

## Settings

`gcp.Settings(...)`; everything can be left out.

| | Default | |
|---|---|---|
| `project`, `quota_project` | found | The project, and the one that pays |
| `scopes` | `[CloudPlatform]` | What tokens are asked for |
| `universe` | the credentials' | Where Google's services are |
| `trust` | nothing | What a [credentials file](#files-from-somebody-else) may name: `local`, `files`, `addresses`, `programs`, `hosts`, `universes` |
| `subject` | | The person to act as (domain-wide delegation) |
| `self_signed` | `false` | The key signs tokens by itself |
| `audience` | | The only API that a self-signed token is for |
| `timeout_ms`, `connect_timeout_ms` | 30,000, 10,000 | For one try |
| `tries` | 5 | In all |
| `first_pause_ms`, `longest_pause_ms` | 500, 30,000 | Between tries |
| `all_tries_ms` | 120,000 | For all tries together, 0 for no limit |
| `patience_ms` | 60,000 | The longest wait that Google may ask for |
| `agent` | | Your program's name, for Google's logs |
| `max_answer` | 64 MB | The largest answer in memory |
| `refresh_before_seconds` | 225 | When a token is renewed, at most a quarter of its life before the end |
| `token_timeout_ms`, `token_limit_ms` | 10,000, 60,000 | For one request for a token, and for all it takes |
| `token_rest_ms` | 1,000 | The rest after a token that couldn't be had |
| `token_seconds` | 3,600 | How long tokens for impersonated accounts live |
| `max_token_answer` | 1 MB | The largest credentials file and token answer |
| `max_tokens` | 1,000 | How many different tokens are kept |
| `metadata_timeout_ms` | 1,000 | Looking for the metadata server |
| `allowed_locations` | `false` | Regional access boundaries: when your organization limits where credentials are used, each call says so (`x-allowed-locations`). `GOOGLE_AUTH_TRUST_BOUNDARY_ENABLED=true` does the same. No call waits for it. |
| `ca_file` | the system's | Your own certificate authority |
| `certificate`, `certificate_key` | | A client certificate: calls go to `*.mtls.googleapis.com` |

## Limits

- **Not tried against the real Google Cloud**, as said above.
- **REST only.** For gRPC, give `session.headers()` to the package `grpc`.
- **No tokens tied to a machine or certificate** (S2A, ALTS, enterprise certificates in a keychain or TPM): they need Google's own programs and a TLS connection that hands over its keys, which BinX doesn't offer. Client certificates in files work.
- **No old gcloud accounts** (`SDKConfig` in Go, `gcloud auth login` without `application-default`): Google's newer libraries left them too.
- **Private Service Connect by IP address** needs a name in your DNS: BinX's HTTP client doesn't send another `Host` than the address's.
- **With `HTTP_PROXY` set, add `169.254.169.254,metadata.google.internal` to `NO_PROXY`**: the HTTP client has no way to step around the proxy for one request.
- **gcloud's file is looked for where macOS and Linux have it**, not in Windows' `%APPDATA%`.
- **What a program for federation writes is limited to 2 MB of memory**, not adjustable.

## Speed

`bench/run.sh` does the same work with this package and with Google's own libraries: `google.golang.org/api` 0.319 with `cloud.google.com/go/auth` 0.24.8, and `google-cloud-secretmanager-v1` 1.14 with `google-cloud-auth` 1.20. They call one pretend server on the same computer (a Go program), and take turns, five runs each. Microseconds, the best and (the middle) one; "tuned" is built with `--unchecked`. On a MacBook M1 with 16 GB, macOS, December 2026, with a load of 3.9 when it began:

| microseconds each | gcp | gcp (tuned) | Go | Rust |
|---|---|---|---|---|
| A key file to a signed token | 5,027 (5,081) | 5,017 (5,036) | 1,298 (1,306) | **936 (950)** |
| The headers with a kept token | 0.32 (0.32) | 0.32 (0.32) | **0.17 (0.18)** | 0.44 (0.44) |
| A small call | **50.3 (50.8)** | 50.8 (51.1) | 71.5 (72.7) | 74.9 (76.4) |
| A call that fails (404), with its details | **52.2 (52.8)** | 52.7 (52.8) | 83.7 (84.6) | 73.3 (73.7) |
| A list of 1,000 secrets, into types | **534 (543)** | 542 (548) | 2,247 (2,267) | 1,002 (1,010) |
| A small call, 32 at a time | **11.7 (12.1)** | 11.8 (11.9) | 22.8 (24.9) | 14.6 (15.3) |

- **Calls are quicker than with both.** Most of a small call is the network and the pretend server, the same for all three. In the list, Rust also reads the times into a type of its own; here and in Go they stay text.
- **Signing loses clearly**: BinX's RSA takes about 2.5 ms for a signature with 2048 bits, and reading the key checks it, which costs as much once more. A program signs once an hour, so it isn't felt, but `session.sign` for thousands of addresses would be.
- **The headers lose to Go** by 0.15 microseconds. They also say which library calls, which the program for Go doesn't.
- `--unchecked` changes nothing here: the time is in the runtime, not in loops.

## Tests

`./test.sh` runs them, at 100% coverage. They talk to pretend servers with keys made on the spot, and whatever would reach the network goes to a proxy where nobody listens. No account is needed.

## License

[Apache License 2.0](LICENSE)
