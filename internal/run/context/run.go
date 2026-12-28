package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/context/`
const script = `
# START RUN OMIT
kubectl config use-context k3d-kubectl-demo
kubectl get nodes
kubectl get pods -A
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
