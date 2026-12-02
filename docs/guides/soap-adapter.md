# SOAP/WSDL Adapter (PROTO-008)

Muster can ingest a WSDL 1.1 `<definitions>` document or a WSDL 2.0
`<description>` document and call its operations as typed commands. The adapter
implements the protocol seam described in
[specs/PROTOCOLS.md](../../specs/PROTOCOLS.md) (§8: SOAP adopted, lowest
priority of the adopted set): ingestion produces protocol-neutral operations,
and each operation is one SOAP envelope over one HTTP POST.

```bash
openapi-cli protocol soap [flags]
```

## Commands

```bash
# Ingest a local WSDL 1.1 document and list its operations (no server contact):
openapi-cli protocol soap --wsdl service.wsdl

# Ingest a WSDL 2.0 <description> document the same way (SOAP 1.2 binding):
openapi-cli protocol soap --wsdl service2.wsdl

# Ingest a WSDL served over HTTP:
openapi-cli protocol soap --wsdl https://api.example.com/service.wsdl

# Call one operation (envelope version from the WSDL's binding; the endpoint
# defaults to the wsdl:service address when --endpoint is omitted):
openapi-cli protocol soap --wsdl service.wsdl \
  --operation EchoService-Echo \
  --args '{"message":"hi","tags":["a","b"]}'

# Print the request envelope (Content-Type, SOAPAction, XML) without sending:
openapi-cli protocol soap --wsdl service.wsdl --operation EchoService-Echo \
  --document

# Get the raw response XML back instead of JSON rendering:
openapi-cli protocol soap --wsdl service.wsdl --operation EchoService-Echo \
  --args '{"_output":"xml"}'
```

## Flags

All nine flags of the command, as `--help` reports them:

| Flag | Type / default | Effect |
|---|---|---|
| `--wsdl` | string, required | WSDL 1.1 or 2.0 document (file path or http(s) URL) |
| `--operation` | string | Operation to invoke, in Service-Operation form; omit to list discovered operations |
| `--endpoint` | string | Invocation endpoint (default: the `wsdl:service` address) |
| `--args` | string, default `{}` | Operation arguments as a JSON object; repeated fields take arrays; `"_output":"xml"` selects raw XML rendering |
| `--soap-version` | string | Force the SOAP envelope version: `1.1` or `1.2` (errors out otherwise); default is the found binding's version |
| `--addressing` | bool | Add the WS-Addressing 1.0 header block (`wsa:Action`, `wsa:To`, `wsa:MessageID`) |
| `--document` | bool | Print the request envelope (and its headers) instead of calling the endpoint |
| `--timeout` | duration, `30s` | Per-call timeout, applied only when the call has no other deadline |
| `-o, --output` | string, `json` | Output format: `json` (pretty) or `raw` (compact) — same shared renderer `protocol graphql` uses |

Omitting `--wsdl` fails before any ingestion: `--wsdl is required: pass a WSDL
1.1 or 2.0 document (local file or http(s) URL)`. An unrecognized
`--soap-version` fails with `invalid --soap-version "%s": supported versions
are 1.1, 1.2`. An operation that is not in the document fails with the plain
error text `operation "NoSuch-Svc" not found in echo.wsdl (discovered:
EchoService-Echo)` — exit 1, no error-code prefix (the adapter returns it as a
bare `fmt.Errorf`).

## What ingestion produces

The document root decides the parser: a `<definitions>` root is WSDL 1.1
(envelope version 1.1 unless the binding says otherwise), a `<description>`
root is WSDL 2.0 (SOAP 1.2 binding). Anything else fails with `soap: document
root %q is neither a WSDL 1.1 <definitions> nor a WSDL 2.0 <description>`.

Operation ids join the service (WSDL 1.1) or interface (WSDL 2.0) name with the
operation name and a dash — the same Service-Operation shape the gRPC adapter
uses, so command-name normalization behaves identically. Listing with `--wsdl`
alone prints every operation as a JSON array; one entry carries:

* `id` — the Service-Operation identifier you pass to `--operation`
* `kind` — `unary`
* `soap_version` — `1.1` or `1.2` (the version a call will use by default)
* `soap_action`, `style`, `endpoint` — the binding's `soapAction`, document/rpc
  style, and the `wsdl:service` address
* `summary` — always the fixed string `Invoke SOAP operation <name>`; the
  document's own `<documentation>` text is not parsed into it
* `parts` — the typed message parts: `name`, `type` (XSD type mapped to its
  JSON type), `required` (`minOccurs != 0`), `repeated` (`maxOccurs` unbounded
  or a value above 1), `nillable`
* `source` — where every fact above came from

Repeated fields accept JSON arrays in `--args`; scalar fields take their JSON
type.

## The request shape: SOAP 1.1 vs SOAP 1.2

The adapter builds the version-appropriate envelope and sends exactly one POST:

| | SOAP 1.1 | SOAP 1.2 |
|---|---|---|
| Content-Type | `text/xml` | `application/soap+xml` |
| Action travels in | `SOAPAction` header | `action` content-type parameter |
| Namespace | the SOAP 1.1 envelope namespace | the SOAP 1.2 envelope namespace |

The version is the binding's by default; `--soap-version` forces it when a
service negotiates differently than its document advertises:

```bash
openapi-cli protocol soap --wsdl service.wsdl --operation EchoService-Echo \
  --soap-version 1.2 --document
```

`--document` never contacts the endpoint, so it doubles as the dry-run for the
wire shape: it prints `Content-Type:`, the `SOAPAction:` header when present,
and the full envelope XML.

## WS-Addressing

`--addressing` adds a WS-Addressing 1.0 header block to the outgoing envelope:

* `wsa:Action` — the operation's SOAPAction / WSDL 2.0 action
* `wsa:To` — the invocation endpoint
* `wsa:MessageID` — a `urn:uuid` value derived from the current time

## Response rendering

By default the Body's payload element is decoded to JSON and printed with `-o
json` (or the compact `-o raw` rendering). Passing `"_output":"xml"` inside
`--args` returns the raw response XML instead; anything other than `"json"` or
`"xml"` fails with `soap: "_output" must be "json" or "xml"`.

## Errors

SOAP faults are parsed from the Body — SOAP 1.1
(`faultcode`/`faultstring`/`faultactor`/`detail`) and SOAP 1.2
(`Code`/`Reason`/`Detail`) — and map onto Muster's error codes with the fault
code preserved as detail (`fault_code`, `fault_version`, plus
`fault_subcode`/`fault_actor`/`fault_detail` when present). A 4xx/5xx HTTP
status that still carries a SOAP fault is mapped as the fault, not as the bare
status.

| Fault code (local part) | Muster error code |
|---|---|
| `Client` / `Sender` | `BAD_REQUEST` (the caller sent it wrong) |
| `Server` / `Receiver` | `INTERNAL_ERROR` (the endpoint failed) |
| `VersionMismatch` | `BAD_REQUEST` (envelope version refused) |
| `DataEncodingUnknown` | `BAD_REQUEST` |
| `MustUnderstand` | `BAD_REQUEST` (a required header was not understood) |
| anything else | `GENERIC_ERROR` |

Transport failures map at the same boundary:

| Situation | Muster error code |
|---|---|
| deadline exceeded (or HTTP 408) | `TIMEOUT` |
| HTTP 429 (honors `Retry-After` as a detail) | `RATE_LIMITED` |
| HTTP 401 / 403 | `UNAUTHORIZED` |
| HTTP 404 | `NOT_FOUND` |
| HTTP 501 | `BAD_REQUEST` (endpoint does not implement the operation) |
| other HTTP 4xx (no fault) | `BAD_REQUEST` |
| other HTTP 5xx (no fault) | `INTERNAL_ERROR` |
| other transport failure | `GENERIC_ERROR` (`soap: transport failure`) |

## Known limits (bounded first row)

* **WS-Security is out of scope**: UsernameToken, X.509 signing and
  WS-SecurityPolicy are not implemented. A WSDL that requires them will ingest,
  but the call will be refused by the service — the limitation is documented,
  never silently ignored.
* **MTOM/XOP attachments are out of scope**, for the same reason: the envelope
  is built as plain XML.
* **One POST per call**: no sessions, no chaining, no multi-operation
  transactions — the same rule the GraphQL and JSON-RPC adapters follow.
* The parser is a light `encoding/xml` reader over the WSDL model (no codegen
  step, no `gowsdl` client generation). Discovery fetches exactly one
  document — the URI you pass to `--wsdl` — and `WSDL <import>`/`<include>`
  targets in other files are not fetched; the facts the adapter surfaces must
  live in that single document.
