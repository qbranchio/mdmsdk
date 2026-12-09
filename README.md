# mdmsdk

Go and Python SDKs for the mdm API: manage tenants, members, groups, devices, profiles, and commands for Apple devices. And `mdm`, a CLI that runs every operation you may call, as you.

> 0.2.1. The Python package installs from this repository until it is on PyPI.

```sh
go get github.com/qbranchio/mdmsdk
pip install "mdmsdk @ git+https://github.com/qbranchio/mdmsdk@v0.2.1#subdirectory=python"
go install github.com/qbranchio/mdmsdk/cmd/mdm@latest   # then: mdm login
```

For agents: `npx skills add qbranchio/mdmsdk --skill mdmsdk -a claude-code`.

License: MIT.
