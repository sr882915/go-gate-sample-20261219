# Go merge checks sample

This disposable repository tests GitHub Actions and GitHub merge rules using the [Go hello example](https://github.com/golang/example/tree/7f05d217867b2af52b0a28c6d1c91df97e1b5b39/hello). The upstream module, license and patent notice are included. The additional CLI tests build and execute the hello binary in a temporary directory.

The test pull requests exercise successful and unsuccessful changes without a local OMP installation. Please leave failing test proposals unmerged.
