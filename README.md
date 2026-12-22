# api

Schema of the external API types that are served by the KubeSphere API server.

# Where does it come from?

api is synced from https://github.com/kubesphere/kubesphere/blob/master/staging/src/kubesphere.io/api. Code changes are made in that location, merged into `kubesphere.io/api` and later synced here.

## Generate the username policy

After editing the username rules or reserved words in [reserved.go](users/reserved/reserved.go), run these commands from the repository root. The first regenerates [username-policy.json](users/reserved/username-policy.json). The second tests the rules and checks that the generated file is current.

```sh
go generate ./users/reserved
go test ./users/reserved
```
