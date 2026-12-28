package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-labels-selector/`
const script = `
# START RUN OMIT
# -l filters by label selector
kubectl get deployments -l tier=frontend
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
