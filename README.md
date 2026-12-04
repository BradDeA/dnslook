# dnslook

**A Simple DNS Lookup & Uptime Monitor Tool Built With Go**

## Features

- Look up A, AAAA, MX, TXT, NS and CNAME records for a domain
- Show every record type by default, or pick specific ones with flags
- Run an uptime monitor that checks every 10 seconds
- Produce JSON output, easy to pipe into other programs or files

## Installation Guide

go version 1.27 or later is required to run this program

If you just want to try it out locally:

- Clone the repository

```sh
git clone https://github.com/BradDeA/dnslook.git
```

- Navigate to the directory

```sh
cd dnslook
```

- Build the program with go

```sh
go build
```

- It can then be run inside the directory with

```sh
./dnslook [domain]
```

If you want to install the tool:

- Run go install

```sh
go install github.com/BradDeA/dnslook@latest
```

If go install doesn't make the command available, you may need to add ~/go/bin to your PATH.

```sh
export PATH=$PATH:$HOME/go/bin
```

## How To Use

If you cloned the repository you can run with:

```sh
./dnslook example.com
```

If you installed with go install:

```sh
dnslook example.com
```

Below is a flag table with all the options available in the program. With no flags, it will print all records.

| Flag     | Description                | Default |
| -------- | -------------------------- | ------- |
| `-a`     | Show A (IPv4) records      | `false` |
| `-aaaa`  | Show AAAA (IPv6) records   | `false` |
| `-mx`    | Show MX records            | `false` |
| `-txt`   | Show TXT records           | `false` |
| `-ns`    | Show NS records            | `false` |
| `-cname` | Show the CNAME record      | `false` |
| `-json`  | Output the profile as JSON | `false` |
| `-watch` | Start the uptime monitor   | `false` |

## Example commands

Print all records

```sh
dnslook example.com
```

Output:

```text
A Records: 172.66.147.243, 104.20.23.154
AAAA Records: 2606:4700:10::ac42:93f3, 2606:4700:10::6814:179a
MX Records: Host: . | Priority: 0
TXT Records:
v=spf1 -all
_k2n1y4vw3qtb4skdx9e7dxt97qrmmq9
NS Records: hera.ns.cloudflare.com., elliott.ns.cloudflare.com.
CNAME Record: None Found
```

Print A records

```sh
dnslook -a example.com
```

Output:

```text
A Records: 104.20.23.154, 172.66.147.243
```

Print A records & MX records

```sh
dnslook -a -mx example.com
```

Output:

```text
A Records: 172.66.147.243, 104.20.23.154
MX Records: Host: . | Priority: 0
```

Print records in JSON

```sh
dnslook -json example.com
```

Output:

```json
{
  "A": ["172.66.147.243", "104.20.23.154"],
  "AAAA": ["2606:4700:10::6814:179a", "2606:4700:10::ac42:93f3"],
  "MX": [
    {
      "Host": ".",
      "Pref": 0
    }
  ],
  "TXT": ["v=spf1 -all", "_k2n1y4vw3qtb4skdx9e7dxt97qrmmq9"],
  "NS": [
    {
      "Host": "hera.ns.cloudflare.com."
    },
    {
      "Host": "elliott.ns.cloudflare.com."
    }
  ],
  "CNAME": ""
}
```

Run the uptime monitor

```sh
dnslook -watch example.com
```

The check repeats every 10 seconds. Press `Ctrl+C` to stop. It ignores all record flags and `-json`

UP output:

```text
UP: 200 115.888662ms
```

DOWN output (domain does not exist):

```text
DOWN: Get "https://nonexistent.example": dial tcp: lookup nonexistent.example: no such host
```

## Uptime Rules

- **DOWN:** the request fails (timeout, DNS failure, refused connection) or the server returns a 5xx status.
- **UP:** any other response, including 4xx. The server answered, so the status code is printed for you to interpret.

## Testing

Run the tests from the project directory:

```sh
go test ./...
```

For per-test output, add the `-v` flag:

```sh
go test -v ./...
```
