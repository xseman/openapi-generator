# Changelog

## [0.6.2](https://github.com/xseman/openapi-generator/compare/v0.6.1...v0.6.2) (2026-12-19)


### Automation

* bump xseman/coverage to v0.4.1 ([#33](https://github.com/xseman/openapi-generator/issues/33)) ([1d5bc1b](https://github.com/xseman/openapi-generator/commit/1d5bc1baaebc2f1f23db75c6084a1e855e0ec6e6))

## [0.6.1](https://github.com/xseman/openapi-generator/compare/v0.6.0...v0.6.1) (2026-12-19)


### Bug Fixes

* **parser:** mark a parameter that wraps an enum ref as one ([#31](https://github.com/xseman/openapi-generator/issues/31)) ([264154c](https://github.com/xseman/openapi-generator/commit/264154ccb1da5f6b1c3c30b89e90df10332ea67b))

## [0.6.0](https://github.com/xseman/openapi-generator/compare/v0.5.0...v0.6.0) (2026-12-08)


### Features

* **cli:** ship an agent skill with skill and skill install ([6303360](https://github.com/xseman/openapi-generator/commit/63033600d59888b10dfee3d31b7d6e05a0c770c0))
* **dart-fetch:** browser credentials, per-call headers, streamed downloads ([#28](https://github.com/xseman/openapi-generator/issues/28)) ([eacca92](https://github.com/xseman/openapi-generator/commit/eacca925786909a0d3be6e5e14856baed0d8aaa0))


### Bug Fixes

* **dart-fetch:** release the connection when a header cannot be sent ([f2552da](https://github.com/xseman/openapi-generator/commit/f2552da14d16eddc3c6bc619555a71a6d0e81803))
* name enum values of non-Latin letters after their letters ([c937cce](https://github.com/xseman/openapi-generator/commit/c937cce01243b789378f769840e769885176da13))
* **parser:** give a request body and a form field their unescaped description ([a546ac1](https://github.com/xseman/openapi-generator/commit/a546ac1fafa9276d0992357cb2e5d3bde09751f7))
* **parser:** sort a path item's parameters by their location ([#27](https://github.com/xseman/openapi-generator/issues/27)) ([1a15a67](https://github.com/xseman/openapi-generator/commit/1a15a6764caf80b9b9108c01641f9e4145a99c57))
* send a query or header parameter of JSON content as its JSON ([35551eb](https://github.com/xseman/openapi-generator/commit/35551eb9e1b61645375eb34f93f4305d8b871a2a))
* **typescript-fetch:** encode basic auth credentials as UTF-8 ([d37dbd6](https://github.com/xseman/openapi-generator/commit/d37dbd6a35517c1d34a442c058e6c06b98f7634b))
* **typescript-fetch:** escape non-ASCII in a JSON-content header ([9c9484c](https://github.com/xseman/openapi-generator/commit/9c9484c6994f67f45ac67d20bc750f5451f7a46c))
* **typescript-fetch:** make the withPackageJson package build and install ([0e233c2](https://github.com/xseman/openapi-generator/commit/0e233c20635a0ddd82a8b767fa7b950ac3eeb202))
* **typescript-fetch:** prefix a tag or operationId that starts with a digit ([#29](https://github.com/xseman/openapi-generator/issues/29)) ([0ceeef0](https://github.com/xseman/openapi-generator/commit/0ceeef0e76f46780a4c7a0a3a425dbba21bf8538))
* **typescript-fetch:** type and convert nullable array items and map values ([0527933](https://github.com/xseman/openapi-generator/commit/05279337be95e3b7d7a6b42bd80e7a335b2e7ee0))


### Testing

* compare two runs of every generator, count coverage across packages ([#21](https://github.com/xseman/openapi-generator/issues/21)) ([004a508](https://github.com/xseman/openapi-generator/commit/004a508039e8e31cfccad96f7f2f87fbbce6d7e8))
* **e2e:** call operations of a leading-digit tag and non-Latin enum values ([#30](https://github.com/xseman/openapi-generator/issues/30)) ([704ae10](https://github.com/xseman/openapi-generator/commit/704ae10dbc9c74803eba90c63181e123c0a5a9b5))

## [0.5.0](https://github.com/xseman/openapi-generator/compare/v0.4.0...v0.5.0) (2026-11-26)


### ⚠ BREAKING CHANGES

* **dart-fetch:** accessToken is FutureOr<String> Function(String name, List<String> scopes), apiKey returns FutureOr<String>, and xxxRequestOpts returns a Future<HttpRequest>.
* **dart-fetch:** an inline object is a class, not a Map<String, Object?>.
* **dart-fetch:** an enum is no longer a Dart enum: a switch over one needs a default, and it has no name or index.
* **dart-fetch:** the useDartIoSender option and defaultHttpSender are gone: the client runs on the web as generated. A program that made requests calls Configuration.close(), or waits for the idle connections.
* **dart-fetch:** generated dart-fetch clients change shape. Integers are int and numbers double (were num), enum values are lowerCamelCase, an alias model is a typedef, an allOf model carries its ancestors' fields, a result is nullable only when the spec allows no body, a date is sent as YYYY-MM-DD, schema defaults are no longer constructor defaults, and the default sdkConstraint is ^3.13.0.

### Features

* **dart-fetch:** abort a call with abortTrigger ([80b8032](https://github.com/xseman/openapi-generator/commit/80b803299b315df85bb4081c31746575862c4c96))
* **dart-fetch:** ask for a credential by scheme and scopes, at once or as a future ([b40f590](https://github.com/xseman/openapi-generator/commit/b40f5902ab91724dec0bc589ba9726796da6fa27))
* **dart-fetch:** declare a class for an inline object ([2697e2e](https://github.com/xseman/openapi-generator/commit/2697e2e6083ec1b183131982288796f5df08800f))
* **dart-fetch:** read an enum value the spec does not list ([6579cec](https://github.com/xseman/openapi-generator/commit/6579cec3218e130faab38a3e5b1958d6ee4f3232))
* **dart-fetch:** read an error body into the model the spec declares ([252d43f](https://github.com/xseman/openapi-generator/commit/252d43fd39d9577b21adb517fd8dfd2f6f84a675))
* **dart-fetch:** send multipart forms, files as UploadFile ([f682085](https://github.com/xseman/openapi-generator/commit/f6820857e450c40cca0daf4a3e0eb64af5ba2226))
* **dart-fetch:** send through the platform's sender, fetch in a browser ([f7ede71](https://github.com/xseman/openapi-generator/commit/f7ede7138400cfc4b11690519ca6a12aea63fcb3))
* **dart-fetch:** stream JSON Lines and server-sent events, tell 2xx bodies apart ([a5bf8d2](https://github.com/xseman/openapi-generator/commit/a5bf8d2fe766d3c2d593d5b13ebb19c11c2272b6))
* **dart-fetch:** tell null from absent, keep undeclared keys ([1e5805a](https://github.com/xseman/openapi-generator/commit/1e5805af8d29f1510151e5cc74f1f1482cddca2d))
* **dart-fetch:** type a union as a sealed class with a variant per member ([dec3195](https://github.com/xseman/openapi-generator/commit/dec319584fcb864b36cfc559f5d472e867f88864))
* **dart-fetch:** type a union listed inline, keep a tagged value's own shape ([1e5222a](https://github.com/xseman/openapi-generator/commit/1e5222a914937d9e9ca18f8768ced51dbc40bde5))
* **dart-fetch:** write parameters in their OpenAPI style ([24ec56c](https://github.com/xseman/openapi-generator/commit/24ec56cb22f81f37cb64230ec8b21fabe18b0396))


### Bug Fixes

* **dart-fetch:** build a multipart boundary dart2js can draw ([6edae22](https://github.com/xseman/openapi-generator/commit/6edae22e6ab2f9bdfed666f634fd8f2848980e96))
* **dart-fetch:** build the client from the parser's flags, as go-fetch does ([ed2c727](https://github.com/xseman/openapi-generator/commit/ed2c727f21e3c734a014893257e3902925fd4bbc))
* **dart-fetch:** call the inherited request and buildUri past a parameter of that name ([65279ad](https://github.com/xseman/openapi-generator/commit/65279ada9a7d5cb5199665960db18faaba7cb202))
* **dart-fetch:** follow a redirect of any method on the VM as fetch does ([5a7f83f](https://github.com/xseman/openapi-generator/commit/5a7f83f6dccb59cce51fee007278b05eebe7c944))
* **dart-fetch:** keep a description over several lines inside its comment ([3250f24](https://github.com/xseman/openapi-generator/commit/3250f24ca34468829a63ae20abc624aa5e7674ea))
* **dart-fetch:** keep an operation's name beside a runtime type, pass the lints ([b190c36](https://github.com/xseman/openapi-generator/commit/b190c369ee6bb0440f519c4f772dd6181ad8727a))
* **dart-fetch:** make a readOnly or writeOnly property optional ([63844a1](https://github.com/xseman/openapi-generator/commit/63844a1b513728c01f4155496a0af974f7865ab6))
* **dart-fetch:** send a binary body as bytes, keep an operation's own name ([75eac3c](https://github.com/xseman/openapi-generator/commit/75eac3ceb1ed9858ea3d6ca500a752f90b1b3fd6))
* **dart-fetch:** try each list or map member of a union in turn ([38c11e4](https://github.com/xseman/openapi-generator/commit/38c11e433b4e9a17f981ade0677475b866c6111d))
* **dart-fetch:** try the next object member of a union when the best fit does not read ([811c8a1](https://github.com/xseman/openapi-generator/commit/811c8a1ece2a51d6894d02e7d21d1da91f86c938))


### Documentation

* **dart-fetch:** describe the generator, its types and its limits ([a596f15](https://github.com/xseman/openapi-generator/commit/a596f1595c28a94aa09a770a51e58c060080c50f))
* **dart-fetch:** reflow the structFields comment ([9dc469a](https://github.com/xseman/openapi-generator/commit/9dc469ae077b3c9ed8eacddade2252dd27656748))


### Automation

* analyze the dart-fetch clients of the feature specs ([dd30c6f](https://github.com/xseman/openapi-generator/commit/dd30c6f9dc76b0dc6e71aaf82c8227bfaab82393))
* **release:** publish the release after its assets are attached ([#17](https://github.com/xseman/openapi-generator/issues/17)) ([3bf5aee](https://github.com/xseman/openapi-generator/commit/3bf5aeefd0f8aa99ac712238dc13722b0d7f3ee5))


### Testing

* **e2e:** analyze every dart-fetch client, record its gaps per case ([f2218f3](https://github.com/xseman/openapi-generator/commit/f2218f3925eb0ef27c1e264d5ccef397b8c205b4))
* **e2e:** hold dart-fetch to every case ([188fa07](https://github.com/xseman/openapi-generator/commit/188fa07f7fb36bd958cc7e405748bb21b2615033))
* **e2e:** send a POST to a 307 and expect its body to arrive ([3ca0c45](https://github.com/xseman/openapi-generator/commit/3ca0c451f822e29ab0c9e68c4634043b683f079c))

## [0.4.0](https://github.com/xseman/openapi-generator/compare/v0.3.0...v0.4.0) (2026-11-09)


### Features

* **go-fetch:** Go client generator, OpenAPI 3.1 normalization, auth fix ([#12](https://github.com/xseman/openapi-generator/issues/12)) ([f2f9cb7](https://github.com/xseman/openapi-generator/commit/f2f9cb734478723b5bcdde5e78d5abb88ef45347))
* **typescript-fetch:** type runtime exports for isolated declarations ([dc9d04a](https://github.com/xseman/openapi-generator/commit/dc9d04a1dd1d75076ad793c682cd662706a3d85d))


### Bug Fixes

* **parser:** keep OpenAPI 3.1 numeric exclusive bounds ([eb87798](https://github.com/xseman/openapi-generator/commit/eb877988bf0335e52d47e6838fb4a5e5476715a2))
* **typescript-fetch:** compile under noUncheckedIndexedAccess and noImplicitOverride ([c4c2caf](https://github.com/xseman/openapi-generator/commit/c4c2cafa2fd9b04133fdf23db40272541a3d010f))
* **typescript-fetch:** fix what the e2e tests find, hold it to strict e2e ([#15](https://github.com/xseman/openapi-generator/issues/15)) ([99cc4e1](https://github.com/xseman/openapi-generator/commit/99cc4e11d49b926f6b924dc94601a90a477ff8ac))
* **typescript-fetch:** keep a CRLF split across stream chunks one line ending ([10a4cb9](https://github.com/xseman/openapi-generator/commit/10a4cb9d75344598f4f398021d36562144c55c88))


### Documentation

* align CLAUDE.md with the conventions of the sibling repos ([aebf867](https://github.com/xseman/openapi-generator/commit/aebf867c0eb2cfb6d7610898368eb198ae0f06e3))
* rename CLAUDE.md to AGENTS.md ([3aa664b](https://github.com/xseman/openapi-generator/commit/3aa664b243138e52a267903b9519f624f6585ffa))


### Build System

* **deps:** upgrade kin-openapi, cobra and mustache, move to go.yaml.in ([c6d7080](https://github.com/xseman/openapi-generator/commit/c6d70804d5fe56cfa3eba64ffcf571905c619766))
* **make:** drop the broken generate target, declare every phony target ([1aba3e1](https://github.com/xseman/openapi-generator/commit/1aba3e1efdbf406deacd2139174b1e023546679b))


### Automation

* run quality checks on template changes, report coverage inline ([a2bca81](https://github.com/xseman/openapi-generator/commit/a2bca8182e938dce91db7ff0f2c31bc00dfd864b))
* typecheck the typescript-fetch clients under strict consumer flags ([c339a95](https://github.com/xseman/openapi-generator/commit/c339a9581d3961703454ac034bc9c84274f20925))


### Maintenance

* keep template whitespace in .editorconfig, add charset and JSON ([c77626a](https://github.com/xseman/openapi-generator/commit/c77626aad0dede26f62ace50085d21d5f183dc2f))
* **lint:** enable the gofmt and gofumpt formatters ([9051a42](https://github.com/xseman/openapi-generator/commit/9051a422f7280578da65671499585c6c4045d3a6))
* **parser:** title-case words without x/text ([af84141](https://github.com/xseman/openapi-generator/commit/af84141112133da8fffc204da1914073429d852e))
* **typescript-fetch:** write params like upstream, split runtime helpers by job ([36823e9](https://github.com/xseman/openapi-generator/commit/36823e9ae7fde5227e5b8cfa7425ff9a9536541a))
* use maps and slices from the standard library ([0f8dc3c](https://github.com/xseman/openapi-generator/commit/0f8dc3cdeed0df022730af575c084a1c10001efc))


### Testing

* **e2e:** generated clients against a validating mock and a FastAPI backend ([#13](https://github.com/xseman/openapi-generator/issues/13)) ([1591d00](https://github.com/xseman/openapi-generator/commit/1591d009bf9543e2848052b779c4124e10709545))

## [0.3.0](https://github.com/xseman/openapi-generator/compare/v0.2.1...v0.3.0) (2026-10-06)


### Features

* **typescript-fetch:** name downloaded files from Content-Disposition ([673753c](https://github.com/xseman/openapi-generator/commit/673753c01baa42f6fbfeedd40595c96792c88938))


### Bug Fixes

* **dart-fetch:** end enum values with a semicolon ([3d3574e](https://github.com/xseman/openapi-generator/commit/3d3574e2f226c3538e6781319f163c0320c11836))
* **parser:** drop null from enum members, name negative numbers apart ([a8c41cd](https://github.com/xseman/openapi-generator/commit/a8c41cdc14e393005d2974cd4d7f44f68f204612))
* **parser:** keep an untyped all-number enum numeric ([20ab9d9](https://github.com/xseman/openapi-generator/commit/20ab9d9eae36a963da1dfd1d30b79c885d64786e))
* **parser:** quote the values of untyped enums, escape backslashes ([849e77e](https://github.com/xseman/openapi-generator/commit/849e77e440ed89d38f05084cf3446ddab9b599e2))
* **parser:** suffix enum members whose values name alike ([1149242](https://github.com/xseman/openapi-generator/commit/114924227e9fe4fdeccec3a4863494af79718d61))
* **typescript-fetch:** enforce not enum and single-value tags in type guards ([0a1f5cb](https://github.com/xseman/openapi-generator/commit/0a1f5cb016c22bb7ee46d78250bcabbe84e4331e))
* **typescript-fetch:** explode object query parameters ([ff63bf3](https://github.com/xseman/openapi-generator/commit/ff63bf3f78e7ac1e5f4425c9a40b5e170264619b))
* **typescript-fetch:** keep null in a oneOf with one nullable member ([35ad535](https://github.com/xseman/openapi-generator/commit/35ad53516b6284619f180ed0f652da23c4d532ca))
* **typescript-fetch:** leave read-only properties out of request bodies ([5b29e37](https://github.com/xseman/openapi-generator/commit/5b29e379ced56e5d72b4c341e686aeddb7ff6c9b))
* **typescript-fetch:** map each element of a map-of-arrays response ([2604b17](https://github.com/xseman/openapi-generator/commit/2604b178494629908bad3451c070d4441fe04436))
* **typescript-fetch:** parse and serialize dates through runtime helpers ([c79a037](https://github.com/xseman/openapi-generator/commit/c79a037b453839d1f98e96b69602db696018ebd4))
* **typescript-fetch:** render the members of top-level enum schemas ([f935f62](https://github.com/xseman/openapi-generator/commit/f935f62ea01078dec901c52fb4b98fc543d45d9a))
* **typescript-fetch:** require inherited properties a model lists as required ([0c62eac](https://github.com/xseman/openapi-generator/commit/0c62eaca19815b84c10adf8bed5d60aceed73eef))
* **typescript-fetch:** send a multipart array of models as one JSON part ([532dd4a](https://github.com/xseman/openapi-generator/commit/532dd4af288f3f133bbb960e33eee5d44591a674))
* **typescript-fetch:** serialize JSON header parameter content ([b56fe7a](https://github.com/xseman/openapi-generator/commit/b56fe7aa3e343c91146429666c4ffbef332f9169))


### Build System

* add samples-dart-fetch target the dart-fetch README refers to ([612cdc1](https://github.com/xseman/openapi-generator/commit/612cdc183971777ba1918d0139c165ed5d4c7ff1))


### Maintenance

* ignore the root CLI build, end samples gitignore with a newline ([d240411](https://github.com/xseman/openapi-generator/commit/d2404110e524f55bce8bfbc4a15f1b85d6101a07))
* **parser:** fold the oneOf null count into the member loop ([50097c2](https://github.com/xseman/openapi-generator/commit/50097c258a43a85c9bcb7e0868fc8cdc42e234d2))
* **typescript-fetch:** drop the dead isNull branch of enum values ([7f4dbae](https://github.com/xseman/openapi-generator/commit/7f4dbaeec35ff75cd773a12984ea9067e46d3941))


### Testing

* add an enum edge-value feature spec ([e95e49a](https://github.com/xseman/openapi-generator/commit/e95e49a508e1cc7e0c7ab15b01aa1104aa8702f9))
* add feature specs and make regress ([7cca37c](https://github.com/xseman/openapi-generator/commit/7cca37cfce0fdf2d6dfbb95db121e8ffcb1654f6))
* flip each generator option on its own in make regress ([b4c7572](https://github.com/xseman/openapi-generator/commit/b4c7572895a863838a30f8b3293fb0231a3aa474))
* **typescript-fetch:** shorten container serialization tests ([300e307](https://github.com/xseman/openapi-generator/commit/300e30799190b76a15bab596d521b90a53a54ccd))

## [0.2.1](https://github.com/xseman/openapi-generator/compare/v0.2.0...v0.2.1) (2026-09-19)


### Maintenance

* self-update, one-runner release ([#7](https://github.com/xseman/openapi-generator/issues/7)) ([e21224d](https://github.com/xseman/openapi-generator/commit/e21224d1226065d3fdafd3f636c339d279064cca))

## [0.2.0](https://github.com/xseman/openapi-generator/compare/v0.1.1...v0.2.0) (2026-09-09)


### Features

* **cli:** add validate command ([96352f1](https://github.com/xseman/openapi-generator/commit/96352f11d71e8b2e7eaa7fe560d48b73822836e5))
* **dart-fetch:** add dart-fetch generator ([915026e](https://github.com/xseman/openapi-generator/commit/915026eecba716acd92de62943008b679cec96c6))


### Bug Fixes

* **typescript-fetch:** align identifier sanitization with upstream ([3a73bef](https://github.com/xseman/openapi-generator/commit/3a73bef3b72ceb049ce1bb040c66a2da7f31e0c8))
* **typescript-fetch:** array-enum naming and ES2022 lib requirement ([0b9ca0d](https://github.com/xseman/openapi-generator/commit/0b9ca0d8793c153dda6c8479cd0f094d8464df89))
* **typescript-fetch:** date, map & composition codegen + stable output ([a21985c](https://github.com/xseman/openapi-generator/commit/a21985c75542d6ee67cc6bc45bb86b12cc9f04f0))
* **typescript-fetch:** expand form params, fix enum names, reserved-keyword escaping, and AbortError handling ([92709a3](https://github.com/xseman/openapi-generator/commit/92709a3d89d9989381c26878fc550fb39a268da8))
* **typescript-fetch:** fix codegen bugs in parser and templates ([f42207f](https://github.com/xseman/openapi-generator/commit/f42207fa0f694052bd2a3e209fb6008afcc9cefc))
* **typescript-fetch:** normalize generated whitespace and JSDoc formatting ([585c9bc](https://github.com/xseman/openapi-generator/commit/585c9bce46ad16d5efee6e4e4b86ecc38fb22cb8))
* **typescript-fetch:** nullable, oneOf and import fixes in templates ([a3d7e17](https://github.com/xseman/openapi-generator/commit/a3d7e1714efd467f3d6a2fc4f7c8bcbf01c91cc6))
* **typescript-fetch:** param enum quoting and inline map oneOf members ([b07525c](https://github.com/xseman/openapi-generator/commit/b07525cd7b0032e01649421a9fc185b1dbbe7590))
* **typescript-fetch:** serialize date and date-time fields and params ([17b9d82](https://github.com/xseman/openapi-generator/commit/17b9d826e4f7f67699c9f391ddaa403d71f539eb))


### Documentation

* **dart-fetch:** add samples README and link it from the root README ([6d69648](https://github.com/xseman/openapi-generator/commit/6d696484e998549792d14d26367330c04bdb21a4))
* document dart-fetch generator ([342b7a9](https://github.com/xseman/openapi-generator/commit/342b7a9854859597604fc8bfda10d13b665c178a))


### Maintenance

* **cli:** move generation pipeline into internal/gen ([3a7166d](https://github.com/xseman/openapi-generator/commit/3a7166de5df0b55bfe7f933e4225b1bed389edcf))
* **parser:** split openapi.go into per-concern files ([cfa0eab](https://github.com/xseman/openapi-generator/commit/cfa0eab5ffbf5e06fca834b29f8a9b583502b754))

## [0.1.1](https://github.com/xseman/openapi-generator/compare/v0.1.0...v0.1.1) (2026-05-21)


### Bug Fixes

* **build:** make golangci-lint latest release pass ([8c407c4](https://github.com/xseman/openapi-generator/commit/8c407c40e28b3f1bfae151ca8d7afcc97e051716))
* **typescript-fetch:** fix instanceOf guards and container-item serialization ([72ee877](https://github.com/xseman/openapi-generator/commit/72ee8775fe3ae76da8434ede51641ebf63c30aaa))
* **typescript-fetch:** fix multipart requests with container-type params ([04321ef](https://github.com/xseman/openapi-generator/commit/04321eff43e6622f2eb6f28bdf4419c7f12502b1))
* **typescript-fetch:** fix TypeScript 'every on never' error in oneOf models ([f043925](https://github.com/xseman/openapi-generator/commit/f0439255555bc8645f0ed19448ef75c75943f17d))
* **typescript-fetch:** restore error prototype chain in error constructors ([5d0c569](https://github.com/xseman/openapi-generator/commit/5d0c56930fb51817d54de2cc02b78e940b7de7d4))
* **typescript-fetch:** use datatypeWithEnum for interface property types ([9562181](https://github.com/xseman/openapi-generator/commit/9562181018cca02ff46a13ac3ff70b940dd57120))


### Documentation

* add convention to not include Copilot co-author trailer in commits ([16b0a5d](https://github.com/xseman/openapi-generator/commit/16b0a5df3cbca95138cb4aa1b2b1c9da5036d821))
* update README with installation instructions and generator docs ([90ee55d](https://github.com/xseman/openapi-generator/commit/90ee55dbdf844c5eacfccb65757c54faed25baa2))


### Automation

* add windows arm64 & release VERSION injection ([cd633d1](https://github.com/xseman/openapi-generator/commit/cd633d15cd8cdaabe78f85d0208b3e5fecf9b856))
* **release:** update workflow ([19de66b](https://github.com/xseman/openapi-generator/commit/19de66b22c612ff7b7befef5f1a151d80d17a875))


### Maintenance

* **samples:** add typescript-fetch generated samples ([c00f67c](https://github.com/xseman/openapi-generator/commit/c00f67c35d4afeb919945edc9a74418a4b974ab4))
* **typescript-fetch:** bump TypeScript devDependency to 6.0.3 ([d651de4](https://github.com/xseman/openapi-generator/commit/d651de4836212022509595dbc2f66a84f93299e1))

## [0.1.0](https://github.com/xseman/openapi-generator/compare/v0.1.0...v0.1.0) (2026-02-04)


### Features

* initial implementation with typescript-fetch client template ([177ac96](https://github.com/xseman/openapi-generator/commit/177ac96cdd9e3168594ad1beb9d6aca488fabad8))


### Bug Fixes

* embed templates using go:embed ([#4](https://github.com/xseman/openapi-generator/issues/4)) ([1265378](https://github.com/xseman/openapi-generator/commit/12653785361f23b134add782d2fad30291da9f8d))
* improve parser & generator type safety and conflict handling ([eb91415](https://github.com/xseman/openapi-generator/commit/eb91415581825530db9c4478ceb06780d2d67083))


### Automation

* add quality & coverage checks and release artifacts ([6dadba9](https://github.com/xseman/openapi-generator/commit/6dadba945aad466419d33834ac96b79bd680640c))
* update token for release-please action ([4fb9343](https://github.com/xseman/openapi-generator/commit/4fb9343c7f9e23f745a0ce46141b6faf3e0f154f))
