## porkdns

This is a library and a CLI tool for interacting with the Porkbun
[DNS API](https://porkbun.com/api/json/v3/documentation/interactive#tag/porkbun-dns).

### CLI

The CLI supports the following features:

+ Listing records
+ Creating records
+ Updating records
+ Deleting records
+ Echoing the IP address the API sees from your requests

As an example, let's say you want to add a new record to the `example.com`
domain:

```sh
portkdns records add example.com <("foo a 10.0.0.1")
```

But, oops, we used the wrong value for the record (which received the id
`1234` when it was created):

```sh
portkdns records update example.com 1234 <("foo a 10.0.0.2")
```

And then later we decide that we need to remove that record:

```sh
portkdns records delete example.com 1234
```

See `porkdns help` for more information.

### CLI Configuration

The CLI tool requires your API key and secret key in order to work correctly.
Use `porkdns config generate` to generate a configuration file. The app will
look for `.porkdns.yaml` in the current directory, the `$HOME` directory, or the
directory specified in the environment variable `PORKDNS_CONFIG_FILE`.

The config file may also be omitted by providing both of the environment
variables: `PORKDNS_API_KEY` or `PORKDNS_SECRET_API_KEY`.
