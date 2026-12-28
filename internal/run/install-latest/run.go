package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/install-latest/`
const script = `
# START RUN OMIT
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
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
