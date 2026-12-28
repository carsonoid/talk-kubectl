package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/context-namespace/`
const script = `
# START RUN OMIT
# change current default namespace
kubectl config set-context --current --namespace=kube-system

# confirm it
kubectl config view --minify | grep namespace:
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
