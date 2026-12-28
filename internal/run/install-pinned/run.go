package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/install-pinned/`
const script = `
# START RUN OMIT
curl -LO "https://dl.k8s.io/release/v1.31.0/bin/linux/amd64/kubectl"
install -D -m 0755 kubectl bin/kubectl
./bin/kubectl help
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
