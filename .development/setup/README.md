# Local setup

Use Linux with Git, Bash, jq, GNU core utilities, Node.js 22 and Go.
The architecture checker needs Go 1.22 or later. For application checks
use the Go version requested by Remote's backend/go.mod. No npm install is
required for the guardrails.

```sh
tools/marketplace architecture
git clone --branch main https://github.com/futrx-com/remote.futrx .core
tools/marketplace check hello-remote
```

Use a dedicated .core checkout. The package check replaces the corresponding
application directory inside that checkout to run Go tests in Remote's
catalog module. Set CORE to an alternate disposable checkout if needed.
Keep it up to date with main to match CI.

For a pull request, fetch the base branch and run
`tools/marketplace check-pr origin/main`. In a fork, use the upstream
base ref and remember that published version tags are queried on origin.
Use check with the app id for uncommitted changes.

For live testing, follow [Develop on your own QA server](../qa/README.md).
Keep the connection file in the remote-applications root. The push tool
uses .core for validation and sends only the selected app to the server.
