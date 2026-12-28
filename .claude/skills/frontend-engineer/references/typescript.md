# TypeScript

Types are erased at runtime. They describe data you control; they do not check data you receive.

## Boundaries

Parse API responses, form data, URL parameters, storage, and environment variables with a schema (Zod, Valibot) and infer the type: `type User = z.infer<typeof User>`. `as User` on a response is a promise without evidence.

## Make invalid states unrepresentable

```ts
type Request<T> =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "error"; error: Error }
  | { status: "success"; data: T };
```

This rules out "loading with an error". Check exhaustiveness:

```ts
default: {
  const unreachable: never = state;
  throw new Error(`Unhandled state: ${JSON.stringify(unreachable)}`);
}
```

## Practical rules

- `strict: true`; consider `noUncheckedIndexedAccess`, because `items[0]` may be undefined.
- `unknown` over `any`, then narrow. In `catch`, the error is `unknown`.
- String unions or `as const` objects over `enum`.
- `satisfies` checks a value while keeping its precise type.
- Derive with `Pick`, `Omit`, and `ReturnType` rather than duplicating, but do not couple UI types to database models.
- Annotate exported functions; let locals be inferred.
- Structural typing accepts any matching shape. Use branded types when mixing `UserId` and `OrderId` would be costly.
- Generics should relate at least two positions. If a type parameter appears once, it is probably unnecessary.

## Component props

- Extend native elements: `React.ComponentProps<"button">`.
- Use a discriminated union when props depend on each other: `{ href: string } | { onClick: () => void }`.
- Generate API types from OpenAPI or GraphQL schemas where available.
