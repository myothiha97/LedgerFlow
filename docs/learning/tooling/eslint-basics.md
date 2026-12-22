# ESLint basics (and how it compares to Go linting)

ESLint is a rule engine, not a fixed list of standards. Staticcheck in Go plays the
same role. You choose the rules, so two repos can give different warnings.

## Three separate things

- **Rule:** the checking logic, for example `prefer-const`. Core rules ship inside
  the `eslint` package. Rules named `plugin/rule` come from `eslint-plugin-<plugin>`.
- **Plugin:** a package that provides rules (`eslint-plugin-jsx-a11y`).
- **Preset (shareable config):** a bundle that turns many rules on at set levels.

## Config files

- ESLint 9 and newer: `eslint.config.js` (flat config), an array of config objects.
  A preset is one object, or an array you spread with `...`.
- ESLint 8: `.eslintrc.json` with `extends`, `plugins` and `rules`. The business
  portal uses this.

## How the strings resolve

- `"react-app"` loads `eslint-config-react-app` from `node_modules`.
- `"plugin:storybook/recommended"` loads `configs.recommended` from
  `eslint-plugin-storybook`.
- `"jsx-a11y/no-autofocus"`: the part before `/` is the plugin name.

## Custom rule

A rule needs a plugin key (the prefix) and a rule key, then you enable it. The
prefix in `rules` must equal the key under `plugins`. Any name works, not only `local`.

```js
plugins: { my: { rules: { 'doc-starts-with-name': docStartsWithName } } },
rules: { 'my/doc-starts-with-name': 'warn' },
```

`docStartsWithName` is an object with `meta` and `create(context)`. `create` returns
visitor functions for AST node types, such as `ExportNamedDeclaration`, and calls
`context.report`. The demo rule (not run yet) mirrors Go's `ST1020`.

## Go vs TS

Go ships stricter defaults, so you hit the rules without choosing them. In TS you
pick and configure each tool. Editor warnings in TS can also come from tsserver
(`ts(2322)` codes) and not from ESLint.

Sources: https://eslint.org/docs/latest/use/configure/ and
https://eslint.org/docs/latest/extend/custom-rules
