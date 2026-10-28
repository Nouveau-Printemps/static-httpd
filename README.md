# static httpd

Simple daemon that creates a performant static file server.

## Usage

```shell
$ static-httpd
Invalid usage.
static-httpd [-proxy-proto] [-address <address>] <path>

$ static-httpd -h
Usage of static-httpd:
  -address string
        address to listen to (default ":8000")
  -proxy-proto
        enable HAProxy protocol

$ static-httpd -address :80 /var/www/
```
