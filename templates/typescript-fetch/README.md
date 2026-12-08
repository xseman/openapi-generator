# TypeScript Fetch Generator

Generates a TypeScript client library using the native Fetch API. This generator
produces clean, type-safe code compatible with modern TypeScript projects.

## Features

- Native Fetch API (no external HTTP client dependencies)
- Full TypeScript type safety with generated interfaces; the client compiles under
  `strict`, `noUncheckedIndexedAccess`, `noImplicitReturns`, `noImplicitOverride`
  and `verbatimModuleSyntax`, and the generated tsconfig.json turns them on
- Support for OpenAPI 3.x and Swagger 2.0 specifications
- Runtime validation with FromJSON/ToJSON converters
- Enum support (string enums or const objects)
- Configurable file naming conventions
- Optional NPM package scaffolding

## Usage

### Basic Generation

```bash
openapi-generator generate \
  -i openapi.yaml \
  -g typescript-fetch \
  -o ./generated
```

### With NPM Package

Generate a complete NPM package with package.json and tsconfig.json:

```bash
openapi-generator generate \
  -i openapi.yaml \
  -g typescript-fetch \
  -o ./generated \
  -p withPackageJson=true \
  -p npmName=@company/api-client \
  -p npmVersion=1.0.0
```

`npm install` builds it with TypeScript 7 into `lib/`, which `package.json`
exports. Its imports end in `.js` unless `importFileExtension` says otherwise:
Node's ES modules need the extension in every relative import.

### With TypeScript Interfaces

Generate interfaces alongside classes for better type flexibility:

```bash
openapi-generator generate \
  -i openapi.yaml \
  -g typescript-fetch \
  -o ./generated \
  -p withInterfaces=true
```

### Production Configuration

Recommended settings for production use:

```bash
openapi-generator generate \
  -i openapi.yaml \
  -g typescript-fetch \
  -o ./src/generated \
  -p withPackageJson=true \
  -p withInterfaces=true \
  -p stringEnums=true \
  -p fileNaming=kebab-case \
  -p useSingleRequestParameter=true \
  -p prefixParameterInterfaces=true
```

## Configuration Options

| Property                    | Type    | Default                        | Description                                                |
| --------------------------- | ------- | ------------------------------ | ---------------------------------------------------------- |
| `withPackageJson`           | boolean | false                          | Generate package.json and tsconfig.json files              |
| `withInterfaces`            | boolean | false                          | Generate interfaces alongside classes                      |
| `useSingleRequestParameter` | boolean | true                           | Use single request object for method parameters            |
| `prefixParameterInterfaces` | boolean | false                          | Prefix parameter interfaces with API class name            |
| `withoutRuntimeChecks`      | boolean | false                          | Skip runtime type validation (FromJSON/ToJSON)             |
| `stringEnums`               | boolean | false                          | Generate string enums instead of const objects             |
| `importFileExtension`       | string  | "", `.js` with withPackageJson | File extension for imports (e.g., `.js` for ESM)           |
| `fileNaming`                | string  | camelCase                      | File naming convention (PascalCase, camelCase, kebab-case) |
| `validationAttributes`      | boolean | false                          | Generate validation metadata for properties                |
| `npmName`                   | string  | spec title, kebab-case         | NPM package name (when withPackageJson=true)               |
| `npmVersion`                | string  | spec version                   | NPM package version (when withPackageJson=true)            |
| `npmRepository`             | string  | -                              | Registry to publish to (when withPackageJson=true)         |

### Configuration File

You can also use a configuration file instead of command-line flags:

```yaml
# config.yaml
withPackageJson: true
withInterfaces: true
stringEnums: true
fileNaming: kebab-case
useSingleRequestParameter: true
prefixParameterInterfaces: true
npmName: "@company/api-client"
npmVersion: "1.0.0"
```

Then generate with:

```bash
openapi-generator generate \
  -i openapi.yaml \
  -g typescript-fetch \
  -o ./generated \
  -c config.yaml
```

## Generated Structure

The generator creates the following structure:

```text
generated/
├── apis/                   # API classes
│   ├── index.ts            # Exports all APIs
│   └── *Api.ts             # Individual API classes
├── models/                 # Model/schema classes
│   ├── index.ts            # Exports all models
│   └── *.ts                # Individual model files
├── runtime.ts              # Runtime helpers (fetch, JSON conversion)
├── index.ts                # Main entry point
├── package.json            # (if withPackageJson=true)
├── tsconfig.json           # (if withPackageJson=true)
└── .openapi-generator/     # Metadata
    ├── FILES               # List of generated files
    └── VERSION             # Generator version
```

## Output Options

### File Naming

Control how generated files are named:

- **`camelCase`** (default): `petApi.ts`, `userModel.ts`
- **`kebab-case`**: `pet-api.ts`, `user-model.ts`
- **`PascalCase`**: `PetApi.ts`, `UserModel.ts`

### Enum Generation

Choose between two enum styles:

**String Enums** (`stringEnums=true`):

```typescript
export enum PetStatus {
    Available = "available",
    Pending = "pending",
    Sold = "sold"
}
```

**Const Objects** (default):

```typescript
export const PetStatus = {
    Available: "available",
    Pending: "pending",
    Sold: "sold"
} as const;

export type PetStatus = typeof PetStatus[keyof typeof PetStatus];
```

### Request Parameters

**Single Request Parameter** (`useSingleRequestParameter=true`, default):

```typescript
updatePet(requestParameters: UpdatePetRequest): Promise<Pet>
```

**Multiple Parameters** (`useSingleRequestParameter=false`):

```typescript
updatePet(petId: number, body: Pet, apiKey?: string): Promise<Pet>
```

### Runtime Checks

**With Runtime Checks** (default):

```typescript
export function PetFromJSON(json: any): Pet {
    return {
        id: json['id'],
        name: json['name'],
        status: json['status'],
    };
}
```

**Without Runtime Checks** (`withoutRuntimeChecks=true`):

```typescript
// No FromJSON/ToJSON functions generated
// Use JSON directly with type assertions
```

## Values on the wire

With runtime checks, `FromJSON` and `ToJSON` convert at every depth: a list
of lists of models, a map of dates, a map of lists of models.

| Schema                                    | TypeScript                                                                                                                                                                                 |
| ----------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `date` / `date-time`                      | `Date`: a day at local midnight; an instant to the millisecond, sent in UTC (a time without an offset is read as local time)                                                               |
| optional and nullable                     | `T \| null`: `null` is sent and read as `null`, a property left out stays out                                                                                                              |
| nullable array item or map value          | `Array<T \| null>`, `{ [key: string]: T \| null; }`; a null item is read and sent as `null`                                                                                                |
| `additionalProperties` next to properties | an index signature; the other keys go through both ways, converted as their schema says                                                                                                    |
| `binary` property of a JSON model         | `string`: JSON holds no bytes, a server writes their text                                                                                                                                  |
| a schema of an array, a map or a scalar   | a type alias that converts as its value does: `type Pets = Array<Pet>`, `type Day = Date`                                                                                                  |
| `oneOf` / `anyOf`                         | the member the discriminator names (its mapping, else the schema's name), one every member pins a property for (a string or an int, of one value or several), else the member it fits best |

| Request                       | Sent                                                                                                                                                        |
| ----------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| path, header, query, cookie   | by `style` and `explode`: `simple`, `label`, `matrix`, `form`, `spaceDelimited`, `pipeDelimited`, `deepObject`; an object as its pairs                      |
| query, header of JSON content | its JSON; a header escapes everything past ASCII as `\uXXXX`                                                                                                |
| cookie, API key in a cookie   | a `Cookie` header: Node.js, Deno and Bun send it, a browser drops it and sends its own cookies                                                              |
| urlencoded form field         | by its `encoding`: a list a field per item (or joined by its delimiter with `explode: false`), `deepObject` key by key (`a[b][0]=x`)                        |
| multipart field               | a list a part per item, an object as a JSON part (a file named `blob`: `FormData` gives a part a type only as a file); a form with a file goes as multipart |

| Response                                             | Result                                                                                                 |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| a 2xx the spec declares without a body (a 204), HEAD | `null`                                                                                                 |
| an empty body where the spec declares one            | a JSON parse error, not `null`                                                                         |
| a 2xx of another body than the result's              | a `ResponseError`, its body unread                                                                     |
| a string or `any` the server sends as text           | the text; a number or boolean sent as text is parsed; an `any` sent as an image or as octets is a file |
| JSON Lines, `text/event-stream` (3.2's `itemSchema`) | `AsyncIterable<T>`, of `ServerSentEvent<T>` (`data`, `event`, `id`, `retry`) for events                |

```typescript
for await (const event of await api.chat({ prompt: { text: "hi" } })) {
    console.log(event.event, event.data);
}
```

A stream stays open until the loop ends or breaks, or the request's
`signal` aborts it.

A model named like a runtime export or a DOM type an API file uses
(`BaseAPI`, `RequestInit`, `FormData`) is prefixed with `Model`; an operation
named like a `BaseAPI` member (`request`) gets the suffix `Operation`; a
property named `constructor` is `_constructor`. A server URL's variables
take their defaults in `BASE_PATH`.

## Import File Extension

For ES modules compatibility, you can specify import file extensions:

```bash
openapi-generator generate \
  -i openapi.yaml \
  -g typescript-fetch \
  -o ./generated \
  -p importFileExtension=.js
```

This generates imports like:

```typescript
import { Pet } from './models/Pet.js';
```

## Custom Templates

You can customize the generated code by providing your own templates:

```bash
openapi-generator generate \
  -i openapi.yaml \
  -g typescript-fetch \
  -o ./generated \
  -t ./my-templates/typescript-fetch
```

The template directory should contain Mustache templates matching the standard
template names (see `templates/typescript-fetch/` in the repository).

## Examples

### Basic Usage

```typescript
import { Configuration, PetApi } from './generated';

const config = new Configuration({
    basePath: 'https://petstore3.swagger.io/api/v3',
});

const api = new PetApi(config);

// Fetch a pet by ID
const pet = await api.getPetById({ petId: 1 });
console.log(pet);

// Add a new pet
const newPet = await api.addPet({
    pet: {
        name: 'Fluffy',
        status: 'available',
    }
});
```

### With Authentication

```typescript
import { Configuration, PetApi } from './generated';

const config = new Configuration({
    basePath: 'https://api.example.com',
    apiKey: 'your-api-key',
    // or
    accessToken: 'your-bearer-token',
});

const api = new PetApi(config);
```

### Error Handling

```typescript
import { ResponseError } from './generated';

try {
    const pet = await api.getPetById({ petId: 999 });
} catch (error) {
    if (error instanceof ResponseError) {
        console.error('HTTP Error:', error.response.status, await error.response.text());
    } else {
        console.error('Error:', error);
    }
}
```

## Compatibility

- **TypeScript**: 4.0+
- **Node.js**: 14+ (with native fetch or node-fetch)
- **Browsers**: All modern browsers with Fetch API support
- **ES Modules**: Full ESM support with `importFileExtension`

## Tips

1. **Use `withInterfaces=true`** for better flexibility when working with
   partial updates or mock data
2. **Use `stringEnums=true`** if you prefer traditional TypeScript enums
3. **Use `kebab-case`** file naming for consistency with modern frontend
   projects
4. **Enable `prefixParameterInterfaces=true`** to avoid naming conflicts in
   large APIs
5. **Use `--skip-validate-spec`** for large Swagger 2.0 specs that take too
   long to validate

## Troubleshooting

### Large Specs Take Too Long

For very large specs (like Kubernetes), skip validation:

```bash
openapi-generator generate \
  -i large-spec.json \
  -g typescript-fetch \
  -o ./generated \
  --skip-validate-spec
```

### Import Errors with ES Modules

Add the `.js` extension to imports:

```bash
-p importFileExtension=.js
```

### Type Errors with Runtime Checks

If you encounter type issues with FromJSON/ToJSON functions, consider disabling
runtime checks:

```bash
-p withoutRuntimeChecks=true
```
