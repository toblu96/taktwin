# Releases

1. **Actions → prepare-release → Run workflow.** It works out the next version from the conventional commits since the last release (a feature makes 0.3.0 of 0.2.1, anything else 0.2.2), or takes the one you give, such as `0.3.0-beta.1`. It sets the version and opens the pull request `chore(release): v…` with the release notes in it.
2. **Add highlights**, if the release has any: on the pull request's branch, copy `highlights-template.md` to `<tag>.md`, such as `v0.3.0.md`, and write them there (see below). Highlights merged to `main` before you start prepare-release are on the branch already. If you forget them, edit the published release's notes on GitHub.
3. **Merge the pull request.** `release-tag` tags it, and the tag builds the app for Windows and macOS and publishes the release with these notes.

The workflows push with the secret `RELEASE_TOKEN`, since what GitHub's built-in token pushes starts no other workflows: the pull request's checks would not run and the tag would build nothing. It is a fine-grained personal access token for this repository only, with read and write access to **Contents** and **Pull requests**. Renew it before it expires.

# The update file

The app looks for a newer version in `update.json`, a file of the newest release in [Wails' update manifest format](https://v3.wails.io/reference/update-manifest/): its version, its notes, and the app for macOS and Windows with their checksums. `scripts/update-file.sh` writes it with Wails' own `wails3 updater manifest` and checks it with `wails3 updater verify`, and the release workflow publishes nothing when that fails.

It is a plain download, which GitHub does not limit as it does its API: 60 requests an hour for everyone behind one internet connection, too few for a class that updates together. When a release has no such file, or it cannot be read, the app asks the API as before (`internal/simapp/releases.go`). Versions up to 0.6.0 only know the API.

The file keeps the notes as they were at the release. Notes edited on GitHub later do not change in the app.

# Release notes

`scripts/release-notes.sh` writes the notes of a release, and the release workflow publishes them. They are made of three parts:

1. **`<tag>.md`** here, such as `v0.2.0.md`, if there is one with more than headings and comments: news and highlights, written by hand. Copy `highlights-template.md` to start one. Start it with `## 👀 Highlights` and give each highlight a `###` heading. Put screenshots in `images/` and name them relatively, as `![The builder](images/v0.2.0-builder.png)`: the script points them at the files of the release's tag. GIFs and images uploaded to GitHub elsewhere work too.
2. **The changelog**, which git-cliff makes from the conventional commits since the tag before (see `cliff.toml`).
3. **`installing.md`**: how to install, the same in every release. `{tag}` and `{version}` become `v0.2.0` and `0.2.0`.

Preview the notes before tagging:

```sh
scripts/release-notes.sh v0.2.0 > /tmp/notes.md
```

The notes are made from the tagged commit, which is the merged release pull request: highlights on its branch, or on `main` before it, are in. That keeps a release's notes the same when it is built again, and its images linked to the tag, so that later changes on `main` leave them alone. To change the notes of a published release, edit them on GitHub or with `gh release edit v0.2.1 --notes-file notes.md`.
