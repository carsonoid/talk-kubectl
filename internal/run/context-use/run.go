package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/context-use/`
const script = `
# START RUN OMIT
# switch current default context
kubectl config use-context k3d-kubectl-demo
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
