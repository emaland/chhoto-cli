# chhoto-cli

A small CLI for managing shortlinks on a [chhoto-url](https://github.com/SinTan1729/chhoto-url) server.

## Install

```sh
go install github.com/emaland/chhoto-cli@latest
```

This drops a `chhoto-cli` binary in `$(go env GOBIN)` (or `$(go env GOPATH)/bin` if `GOBIN` is unset). Make sure that directory is on your `PATH`.

## Configure

Point the CLI at your server and supply the API key (`CHHOTO_API_KEY` on the server):

```sh
chhoto-cli config set --server https://frob.link --api-key <your-api-key>
```

Config is written to `~/.config/chhoto-cli/config.json` with `0600` perms. View it (API key is masked) with:

```sh
chhoto-cli config show
```

## Usage

```
chhoto-cli new <longurl> [<shorturl>] [<expiry-delay>]
    Creates a new shorturl.
    If shorturl is not provided, it will be generated automatically.
    Expiry delay should be in seconds. Default is 0, meaning no expiry.

chhoto-cli delete <shorturl>
    Deletes a given shorturl.

chhoto-cli expand <shorturl>
    Prints info about a particular shorturl.

chhoto-cli getall
    Prints info about all shorturls on the server.

chhoto-cli getconfig
    Prints the backend config.
```

### Examples

```sh
# Auto-generated slug
chhoto-cli new https://anthropic.com
# → https://frob.link/zippy-lemur

# Custom slug
chhoto-cli new https://anthropic.com ant

# Expires in one hour
chhoto-cli new https://anthropic.com temp 3600

chhoto-cli expand ant
chhoto-cli getall
chhoto-cli delete ant
```
