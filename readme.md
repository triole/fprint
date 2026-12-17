# Fprint ![goreleaser](https://github.com/triole/fprint/workflows/build/badge.svg)

<!-- toc -->

- [Synopsis](#synopsis)
- [Usage](#usage)
- [Config files](#config-files)
- [Build](#build)

<!-- /toc -->

## Synopsis

Figlet print: a simple shell tool to print text strings with figlet fonts. The [go-figure](https://github.com/common-nighthawk/go-figure) repository is the basis for the code and fonts in the `src/figure` folder.

## Usage

```shell
fprint hello
# or
echo hello | fprint
```

Run `fprint -h` to find out what it can do.

## Config files

Settings can be passed by command line arguments or by config. Configs are in yaml format and used with the `-k` parameter. Every text line is an entry in the top-level array. Each entry determines how its line is printed and the array order determines the print order.

```yaml
- text: "main text"
  font: "univers"
  color: "yellow"
- text: "second line"
  font: "big"
  color: "red"
```

`font` is optional: when omitted, the text is printed as plain text without a figlet font. `color` defaults to `white`, and `text` defaults to the built-in default message when omitted. Command line flags provide fallbacks for omitted `font` and `color` values.

## Build

Either build by hand or use [task](https://github.com/go-task/task).

```shell
# this
go build

# or that
task

# remember what you can do if you have 'task'
task -l
```
