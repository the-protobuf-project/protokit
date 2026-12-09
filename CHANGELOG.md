# Changelog

All notable changes to protokit are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.4.6] — 2026-12-09

### Added

- **Structure a model with a fixed database needs.** A `StructureReader` can
  now describe an existing schema in AIP terms without changing it. Each is
  opt-in; unset, none of them changes the build.
  - `ColumnStructure.Nullable` (`NullNotNull`, `NullNullable`) decides NULL
    apart from `field_behavior`, so a server-set field is NOT NULL without
    being REQUIRED (AIP-203).
  - `ColumnStructure.Parent` names the pattern variable an existing column
    stores, so `customRoles/{custom_role}/grants/{grant}` uses `role_id`
    instead of adding `custom_role_id`. `Table.ParentColumns` lists each
    parent's column, and the paging index and its consumers use it.
  - `TableStructure.SkipPagingIndex` leaves out the `(parent, primary key)`
    paging index (`Table.SkipPagingIndex`).
  - `ColumnStructure.NoConstraint` keeps a `resource_reference` from becoming a
    foreign key: no relation, constraint or index. `Table.SoftReferences`
    records it, resolved to its target.
  - `schema.EnumStructureReader` (optional) stores an enum as text:
    `Enum.Text`, with each value's stored string in `EnumValue.MapName`. A
    required column defaults to the first stored string.
  - `schema.OneofStructureReader` (optional) stores a oneof as its member
    columns only, with no `<oneof>_case` column or enum.
- `EnumValue.Number` (the proto value number) and `Index.AutoNamed` (set when
  the name was generated rather than declared).

### Fixed

- **Self-relations are named.** A `resource_reference` to its own resource got
  an unnamed relation, which Prisma rejects as ambiguous. It is now named on
  both sides, as a model pair with two relations already was. Only
  self-relations change.
- **A declared index may name a field.** `TableStructure.Indexes` columns were
  matched to column names only, so naming the field of a renamed column left an
  index on an unknown column. A name that is no column but is a field now means
  that field's column.
- The model docs (`docs.WriteModelDetail`) show a text-stored enum's column as
  its storage type and list its stored strings.

## [1.4.5] — 2026-12-09

### Added

- **The runtimes' record backends as datasource providers.** `ParseProvider`
  accepted only `postgres`, `mongodb` and `evm`, so a resource kept in SQLite
  or a Tauri store had to claim Postgres. It now also accepts `mysql`
  (`mariadb`), `sqlite` (`sqlite3`), `d1`, `redis` and `tauri_store`
  (`tauri-store`), the backends runtime-rs's `tpp-database` and runtime-go's
  `database` provide. The IR still infers canonical PostgreSQL types for them;
  each generator refuses a provider it cannot render. `Provider.Relational`
  reports which are SQL databases, and only those colocate constraints across
  databases.
- **`schema.IDNone`: no surrogate key, whatever the datasource.** A relational
  datasource synthesizes a ULID `id` unless the backend names a strategy, and
  there was none for "keep the AIP identifier as the primary key". `IDNone`
  is that strategy, for a resource only ever addressed by its resource name.
  The defaults are unchanged.
- **`schema.IDStrategyResolver`: a layout's key policy.** An optional
  interface a `LayoutResolver` implements to name a message's strategy from
  its config (for example `IDNone` for resources keyed by name). It applies
  only where every `StructureReader` left the strategy unspecified, so an
  annotation still wins over the config, which wins over the datasource's
  default. A layout without it changes nothing.

## [1.4.4] — 2026-12-05

### Fixed

- **Release assets publish again** (#23). `release-module.yaml` ended in
  `startup_failure` on every tag from v1.3.0 through v1.4.3, so none of them got
  its supply-chain archive: the SLSA generator's `upload-assets` job declares
  `contents: write`, and GitHub refuses a run whose caller grants less, even for
  a job that would be skipped. The provenance job now grants it; the generator
  still uploads nothing. The fix applies from the next tag.

## [1.4.3] — 2026-11-30

### Changed

- Bumped `actions/setup-go` from 7.0.0 to 7.1.0 (#21).

### Fixed

- **The lint rule accepts an AIP-123 service name as a resource type's host.**
  It warned for every resource whose type host was not its proto package, so
  `fleet.example.internal/Robot`, the form AIP-123 asks for, warned on every
  run of every plugin. A host is now accepted when it is the package or any
  `google.api.default_host` the request declares (port ignored). The split the
  rule was written for is reported directly: a package whose resource types use
  several hosts, which puts its tables in one schema per host.

## [1.4.2] — 2026-11-24

### Added

- **`apispec`: a source-neutral API model.** Named types (objects, inputs,
  enums, unions, scalar aliases, maps) with typed, constrained fields, and
  operations with their HTTP binding, parameters, body, responses, security and
  a detected paging contract (`DetectPagination`: AIP-158 tokens, cursors,
  offset/limit, page numbers, Relay). Records facts, never AIP conclusions.
  Document-level security is `Spec.DefaultSecurity`; `Spec.EffectiveSecurity`
  applies it to operations that do not declare their own. `Constraints.Merge`
  intersects two constraint sets keyword by keyword.

- **`openapi`: a Swagger 2.0 / OpenAPI 3.0 / 3.1 frontend.** Self-contained
  (yaml.v3) loader with local/relative/URL `$ref`s and cycles; allOf merging,
  oneOf/anyOf unions and nullable wrappers, discriminators, const enums,
  3.1 type arrays and numeric exclusive bounds, every validation keyword,
  2.0 body/formData parameters, webhooks and callbacks, tags and x-tagGroups.
  Inline schemas lift to deterministic names; dotted names (Kubernetes) use
  their last segment. Exercised on Stripe, GitHub, Kubernetes, Asana, Petstore.

- **`graphql/spec`: GraphQL → apispec**, keeping interfaces, unions,
  deprecation, defaults, applied directives and custom scalars; engine
  plumbing is marked `Generated` through the new optional
  `dialect.TypeFilter`, and `dialect.Detect` picks Hasura only when the
  schema looks like one.

- **`graphql/introspect`: fuller introspection.** The query now asks for
  deprecation and possible types; SDL parsing fills defaults, deprecation,
  union members/interface implementations, applied directives and
  `@specifiedBy`, and declares stubs for undeclared directives (federation's
  `@key`, Prisma's `@unique`) so real-world SDL loads. All additive.

## [1.4.1] — 2026-11-19

### Changed

- Dependabot updates and CI/CD changes are routed to Infra & Devops through
  `CODEOWNERS` (#17).

- Bumped the GitHub Actions group (#16) and `google.golang.org/protobuf` from
  1.36.11 to 1.36.12 (#18).

### Fixed

- **An unresolved reference is stated as a fact, not a TODO** (#19). A soft
  FK's note lands in every generator's output (column comments, SQL
  `COMMENT ON`), so it now reads `Unresolved reference to …` instead of
  `TODO: unresolved reference to …`.

## [1.3.8] — 2026-10-29

### Changed

- **A join table's target-side foreign key no longer cascades.** The rows of a
  repeated `google.api.resource_reference` still go with their owner, but their
  key to the target now takes a singular reference's default action (none, so
  the database refuses to delete a target a row still names) instead of
  `CASCADE`, which silently took the deleted target out of every owner's list.
  An explicit `on_delete` on the field still sets both. Schemas change: the
  constraint is rewritten without `ON DELETE CASCADE` (Prisma: `Restrict`).

## [1.3.7] — 2026-10-29

### Added

- **`schema.Table.Join`: what a many-to-many join table stores.** A join table
  synthesized for a repeated `google.api.resource_reference` now records the
  owner message, the field, the owner and target key columns and, for a nested
  target, the column holding its full name. A target persisting the repeated
  field reads its rows from here instead of re-deriving the join's naming, which
  before left the field written nowhere.

- **`schema.EponymousTableResolver`: keep eponymous table names while deduping.**
  An optional interface on a `LayoutResolver`. With it, `DedupeSchemaTable`
  keeps `"venue"."venues"` as it is instead of renaming it `"resource"`, and
  still shortens prefixed tables. Opt-in: renaming an existing table is a
  migration that most tools (Prisma among them) write as a drop and a create.

### Changed

- Bumped `github.com/vektah/gqlparser/v2` from 2.5.62 to 2.5.64 (#15).

## [1.3.6] — 2026-10-26

### Added

- **`schema.DocumentResolver`: message fields stored as JSON.** An optional
  interface on a `LayoutResolver`. A field of a message type it names becomes
  one JSON column, marked `Column.Document`, instead of a table of its own with
  a foreign key. Without it every relationalizable message is normalized, as
  before.

### Fixed

- **Messages sharing a simple name in one schema stay two models.** A nested
  `GuaranteePayment.Address` beside a top-level `Address` takes its enclosing
  messages' names (`GuaranteePaymentAddress`), as enums already did; tables
  that pluralize alike (`Tax`, `Taxes`) are named apart.

- **Identifiers fit Postgres's 63-byte limit.** A longer table, column or enum
  type name (and enum label) is cut and suffixed with a hash of the whole
  (`naming.FitIdentifier`), so two long names sharing a prefix no longer
  become one.

## [1.3.5] — 2026-10-25

### Fixed

- **Two enums sharing a simple name in one schema stay two enums.** The IR
  looked enums up by simple name, so `Webhook.State` and `Delivery.State` in
  one package became one enum: the second column took the first's values, and
  protoc-gen-store's GORM converters failed to compile against the second
  proto type. Enums are now keyed by full proto name, as oneof discriminators
  already were, and the colliding ones are named apart by their enclosing
  messages (`WebhookState` / `webhook_state`); two top-level enums of
  packages merged into one schema gain the package domain (`CartPhase`). An
  enum whose simple name is unique in its schema keeps it, so existing output
  is unchanged.

## [1.3.4] — 2026-10-24

### Added

- **Foreign keys across databases: `Table.ExternalForeignKeys`.** A reference
  whose target is generated into another database of the same run (a generator
  routing packages into several databases that share one physical database:
  same provider, same URL) becomes a constraint-only foreign key there, with
  `ForeignKey.ReferencedDatabase` naming the target's database. It carries no
  relation — no association, no `HasManyRef`, the column's `FKModel` stays
  empty — because each database renders on its own and cannot name another's
  models; a target that writes DDL into the shared database renders it, every
  other target ignores it. The target is matched by AIP resource type
  (`ForeignKey.ReferencedType`) or, for a parent from a nested pattern, by
  resource pattern (`ForeignKey.ReferencedPattern`), never by model name.

  ON DELETE is NO ACTION unless the reference sets one explicitly, and a
  parent's synthesized CASCADE gives way to it. Rows are soft-deleted (AIP-164),
  and a soft delete is an UPDATE that fires no referential action, so a
  soft-deleted target stays referenceable; the constraint acts only at the
  purge, where it refuses to remove a row that is still referenced instead of
  letting one database's purge delete (or orphan) the other's rows.

  A target in another physical database, or matching more than one table, or
  with no column the values can match, stays a soft FK, and the `ref`
  diagnostic says which. No dangling constraint is emitted.

- **Reference discovery: `Options.References`.** buf invokes a plugin once per
  input, so a module generated in another run — freebusy's protos in one, the
  RFC module's in the next — was never seen, and every reference into it was a
  soft FK. A reference no table of the run matches is now looked up in files
  the run does not generate: first the request's own non-generated files (its
  import closure), then the reference images listed in `Options.References` —
  binary `FileDescriptorSet`s such as `buf build <module> -o x.binpb` writes,
  read only for lookup and never generated. Their tables are built with the
  run's own readers, layout and naming passes, so a discovered constraint names
  the table and column the module gets when it is generated itself. A target
  found this way in the same physical database becomes a constraint-only FK in
  `Table.ExternalForeignKeys`, NO ACTION on delete; one not found anywhere stays
  a soft FK. Discovery runs only on the first miss.

- **`ForeignKey.Kind` (`schema.ReferenceKind`) records how each reference
  resolved:** `ReferenceLocal` (this database, this run), `ReferenceCrossDatabase`
  (another database of this run), `ReferenceDiscovered` (found by discovery,
  not generated here) or `ReferenceUnresolved` (a soft FK), with
  `ForeignKey.Unresolved` (`schema.UnresolvedReason`) saying why: not found,
  ambiguous, another physical database, or no name column.
  `Table.UnresolvedForeignKeys` keeps the soft FKs' records; nothing renders
  from it.

### Fixed

- **A resource_reference resolves by resource type first.** Resolution by
  model name missed every target whose name was qualified on a collision
  (`Resource` → `ResourceResource`), leaving a soft FK to a table in the same
  database. It now matches the target's `google.api.resource` type, then falls
  back to the model name. A reference only the type (or a parent only the
  pattern) resolves gets a constraint-only FK, not a relation: its column has
  always stored the full name as written, and a relation would make the
  generated repositories store the bare id instead. No stored value changes.

- **A reference to a nested resource targets its name column.** Such a column
  stores the whole resource name (a leaf id cannot rebuild it), yet the FK
  pointed at the target's surrogate id, so the constraint would reject every
  row. `ReferencedColumn` is now the target's unique IDENTIFIER (`name`)
  column, and the column's type follows it. Every FK now references the column
  holding what its column stores: the primary key for a relation to a top-level
  resource, a parent FK and an embed FK (bare ids); the name column for a
  relation to a nested resource and for every constraint-only resource_reference
  (full names, AIP-122). A relation to a nested resource with no unique name
  column becomes a soft FK instead of a constraint on the wrong column.

## [1.3.3] — 2026-10-23

### Added

- **`update_time` is indexed.** Reading what changed since a moment (a sync,
  a change feed, a List ordered by `update_time`) no longer scans the table.

### Fixed

- **Duplicate indexes are dropped.** An index with the same columns, in the
  same order and of the same uniqueness as another on its table is removed; a
  named one is kept over an unnamed one.

## [1.3.2] — 2026-10-21

### Added

- **A paging index for every nested resource.** A `(parent, primary key)`
  index replaces the synthesized single-column index on the parent, so an AIP
  List page is read already ordered and stops after the page size, instead of
  sorting all of a parent's children for every page. A declared index starting
  with those columns is left as it is.

### Changed

- Bumped `github.com/vektah/gqlparser/v2` from 2.5.36 to 2.5.62 (#10, #11, #12,
  #13) and the GitHub Actions group (#9, #14).

## [1.3.1] — 2026-08-27

### Added

- **`buffers` package: a message-graph IR for serialization schema.** Descriptors
  in, a target-agnostic graph of files, messages, fields, oneofs, enums and
  services out, with every field pinned to a target slot that does not move
  between runs.

  It is a third frontend rather than a use of the existing two, because both fail
  for a serialization target in ways that are not fixable by configuration. The
  schema IR keeps only resources and what is reachable from them — so a plain
  `Vector3` has no representation, while a `.fbs` that omits it does not compile —
  and it folds the four 64-bit widths into one type, which silently reinterprets
  every negative value in a format that distinguishes `Int64` from `UInt64`. The
  service IR materializes nothing that no method mentions, and a `.proto` of pure
  messages with no service at all is the common input here.

  Slot derivation (`ordinal.go`) and the ledger that records it (`lock.go`) are
  the point of the package: proto field numbers are 1-based and sparse, Cap'n
  Proto ordinals 0-based and contiguous, FlatBuffers ids consumed two at a time by
  a union, and a mapping recomputed per run changes silently when a field is
  deleted. A build that would assign a different slot than the ledger records
  reports it instead of shipping it.

- **`buffers.AnnotationReader`: the vocabulary seam for the new IR.** A generator's
  own options reach the walk as plain neutral structs — descriptor in, struct out —
  in the same shape `schema.StructureReader` uses, so protokit still imports no
  annotation module. `buffers.Vocabulary` carries that vocabulary's option
  spellings for diagnostic hints, so a message telling someone what to type names
  their option rather than one protokit invented, and `buffers.NoAnnotations`
  builds a complete schema from a `.proto` that declares no options at all.

  The nine neutral structs are pinned by `TestNeutralTypesStayPlain` alongside the
  schema IR's, so a field typed as a plugin's option message fails CI rather than
  compiling.

## [1.3.0] — 2026-08-25

### Added

- **`service` package: a service-level IR.** Descriptors in, routes out.
  It reads `google.api.http`, `resource`, `field_behavior`, `field_info` and
  `method_signature`, classifies methods against the AIP standard methods
  (131–136, 231–235), resolves path/body/query binding, and derives the status
  set each binding can produce.

  `service/httprule` carries the path-template grammar, the opcode compiler and
  the conflict analysis. **An ambiguous route table now fails the build**,
  naming both bindings and an example path that matches each, rather than being
  resolved by registration order at request time.

- **`header.SetProject`** overrides the generated-file credit line
  independently of the tool name.

  `SetTool` derives the project URL by stripping `protoc-gen-` from the binary
  name. That is right only when a repository is named after its generator:
  `protoc-gen-http` lives in `grpc-gateway-rs`, so the derived link pointed at
  `the-protobuf-project/http`, which does not exist. A generator whose binary
  and repository names differ should call `SetProject` with a value it derives
  from its own module path, so a repository rename cannot leave a dead link.

- **GitHub artifact attestation on releases.** Every release now carries a
  Sigstore bundle over the supply-chain archive, verifiable with
  `gh attestation verify` and nothing else installed.

  It is deliberately redundant with the SLSA provenance: same claim, different
  verifier. `slsa-verifier` is a separate binary a consumer must obtain and
  trust before they can check anything, and the SLSA provenance remains the
  stronger claim — Build L3 from an isolated builder, where the GitHub
  attestation is a self-attestation at L2. Neither replaces the other.

### Changed

- **Release assets are one archive, not four loose files.** A release now
  carries `protokit-<version>-supply-chain.zip` — the SBOM, its cosign
  signature and certificate, and the SLSA provenance — plus the attestation
  over that archive.

  The four files only mean anything together, so shipping them separately
  invited fetching a subset. The attestation stays outside the archive because
  it attests the archive, and it removes the need for a separate checksum:
  `gh attestation verify` computes and checks the digest itself.

  The archive is **not** byte-reproducible and does not claim to be — the SBOM
  embeds its own generation timestamp. Integrity comes from the attested
  digest, which is a different property.

  **Migrating a verification script:** download
  `*-supply-chain.zip` and `*.sigstore.json` instead of the four assets, run
  `gh attestation verify` on the archive, then `unzip` before the existing
  cosign and slsa-verifier steps. See `docs/RELEASE.md`.

## [1.2.2] — 2026-08-19

### Added

- **Release module workflow and `docs/RELEASE.md`** (#6). Every `v*` tag
  publishes a CycloneDX SBOM, a keyless cosign signature over it and SLSA Build
  L3 provenance; `docs/RELEASE.md` is the third-party verification procedure.

## [1.2.1] — 2026-08-12

### Added

- **SPI freeze and import-boundary gate** (#4). `spi_test.go` pins every
  signature of the Go SPI at compile time, `TestNoPluginProtoImports` fails the
  build when protokit imports an annotation module, and
  `TestNeutralTypesStayPlain` keeps proto messages out of the neutral types.
  [docs/ownership.md](docs/ownership.md) records where vocabulary lives.

### Changed

- **Structure precedence.** With no vocabulary of its own to read first, protokit
  resolves structure from the registered `StructureReader`s in sorted `Key` order
  (first non-empty answer wins), then the `LayoutResolver`, then its own defaults.
  Where two readers set the same option, the first wins and the second is reported
  as a `lint` diagnostic naming both — previously this diagnostic named
  `protokit.v1` as the fixed winner.

- **Deprecation diagnostics no longer name a replacement vocabulary.** protokit
  owns no annotation module and so knows of none; a `DeprecatedStructure` reader
  supplies that half through `StructureDeprecation()`, which is rendered after an
  em dash as before.

- **`TestNoPluginProtoImports` has no exemptions.** `allowedExact` is removed, and
  `protokit.v1`'s former stub path is pinned in `TestBoundaryPatterns` as a
  *violation* — re-adding the module by re-adding the exemption now fails.

### Removed

- **BREAKING: `protokit.v1` is gone.** The proto module (`protobuf/protokit/v1/`)
  and its committed stubs (`protobuf/protokitpbv1/`) are deleted. protokit now
  reads AIP and nothing else; every annotation vocabulary, the neutral one
  included, arrives through a `StructureReader` the plugin registers.

  The vocabulary moved to store as `entity.v1`
  (`buf.build/the-protobuf-project/entity`), with the reader over it shipped as
  the nested module `github.com/the-protobuf-project/store/entity`. **Protos
  annotated with `(protokit.v1.*)` must migrate to `(entity.v1.*)`**; the option
  shapes and field numbers are unchanged, so the migration is the import line, the
  option prefix, and a `buf dep update`.

  Two reasons, in order of weight. The vocabulary is persistence-shaped —
  `datasource`, `table`, `column`, `id_strategy` — and web3 has no datasources and
  no tables, so holding it here made the neutral engine a persistence engine with
  a generic name and handed every future non-relational plugin a vocabulary it
  could not use. And the import-boundary test added in 1.3.0 carried an allowlist
  entry for it: the gate enforcing "protokit imports no annotation module" had an
  exemption for the one module protokit imported.

  What guarantees two plugins still derive the same neutral names is a *shared
  reader implementation* they both import, not protokit owning the proto. See
  [docs/ownership.md](docs/ownership.md), rule 4.

- **The BSR publish workflow** (`.github/workflows/publish.yml`), along with
  `buf.yaml`, `buf.gen.yaml`, and CI's `Proto` and `API lint` jobs. With no proto
  module in this repository there is nothing to publish, which also retires the
  `BUF_TOKEN` requirement for protokit.

The Go SPI is unchanged: every signature pinned by `spi_test.go` in 1.3.0 still
holds. What changed is which annotations protokit reads, which is a behavioral
break for any proto carrying `(protokit.v1.*)` options.

## [1.2.0] — 2026-08-11

### Added

- `protokit.v1` table options and the facet model (#2).

### Changed

- Bumped the GitHub Actions group (#3).

## [1.1.0]

- GraphQL dialect abstraction and introspection support (#1).

## [1.0.0]

- Initial release.

[Unreleased]: https://github.com/the-protobuf-project/protokit/compare/v1.4.5...HEAD
[1.4.5]: https://github.com/the-protobuf-project/protokit/compare/v1.4.4...v1.4.5
[1.4.4]: https://github.com/the-protobuf-project/protokit/compare/v1.4.3...v1.4.4
[1.4.3]: https://github.com/the-protobuf-project/protokit/compare/v1.4.2...v1.4.3
[1.4.2]: https://github.com/the-protobuf-project/protokit/compare/v1.4.1...v1.4.2
[1.4.1]: https://github.com/the-protobuf-project/protokit/compare/v1.3.8...v1.4.1
[1.3.8]: https://github.com/the-protobuf-project/protokit/compare/v1.3.7...v1.3.8
[1.3.7]: https://github.com/the-protobuf-project/protokit/compare/v1.3.6...v1.3.7
[1.3.6]: https://github.com/the-protobuf-project/protokit/compare/v1.3.5...v1.3.6
[1.3.5]: https://github.com/the-protobuf-project/protokit/compare/v1.3.4...v1.3.5
[1.3.4]: https://github.com/the-protobuf-project/protokit/compare/v1.3.3...v1.3.4
[1.3.3]: https://github.com/the-protobuf-project/protokit/compare/v1.3.2...v1.3.3
[1.3.2]: https://github.com/the-protobuf-project/protokit/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/the-protobuf-project/protokit/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/the-protobuf-project/protokit/compare/v1.2.2...v1.3.0
[1.2.2]: https://github.com/the-protobuf-project/protokit/compare/v1.2.1...v1.2.2
[1.2.1]: https://github.com/the-protobuf-project/protokit/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/the-protobuf-project/protokit/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/the-protobuf-project/protokit/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/the-protobuf-project/protokit/releases/tag/v1.0.0
