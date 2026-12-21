# ork docs

This is the public documentation site for ork, built with Astro Starlight.

[![Built with Starlight](https://astro.badg.es/v2/built-with-starlight/small.svg)](https://starlight.astro.build)

## Development

Local development and CI use the Node.js version in [`.nvmrc`](.nvmrc). From the `docs` directory, run the following with nvm installed.

```sh
nvm install
npm ci
npm run dev
```

## Build

```sh
npm run build
```

The root [`notes/`](../notes/) directory contains indexed contributor design notes. Public user documentation belongs under `docs/src/content/docs`.
