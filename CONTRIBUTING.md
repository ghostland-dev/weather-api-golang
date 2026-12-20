# Contributing to Weather API

Thanks for your interest in improving Weather API. Issues and pull requests are welcome.

## Reporting a bug or asking for a feature

Open an [issue](https://github.com/ghostland-dev/weather-api-golang/issues) and include:

- what you expected to happen and what happened instead,
- the steps to reproduce it,
- your environment (OS, runtime versions, browser if relevant).

## Submitting a change

1. Fork the repository and create a branch from `main`: `git checkout -b feat/short-description`.
2. Keep each pull request focused on one change.
3. Run the checks described in the [documentation](https://ghostland-dev.github.io/weather-api-golang/) before you push.
4. Write commit messages in the imperative mood, for example `Add forecast endpoint`.
5. Open a pull request that explains what changed and why.

## Working on the documentation

The documentation site is built with [MkDocs Material](https://squidfunk.github.io/mkdocs-material/) from the `docs/` folder and published to GitHub Pages on every push to `main`.

```bash
python -m venv .venv && source .venv/bin/activate
pip install -r requirements-docs.txt
mkdocs serve            # live preview on http://127.0.0.1:8000
mkdocs build --strict   # the same check CI runs
```

## Security

Please do not open a public issue for a security problem. Contact the maintainer privately through [ismail-mouyahada.com](https://www.ismail-mouyahada.com) instead.
