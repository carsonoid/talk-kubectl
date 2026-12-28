package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-labels-column/`
const script = `
# START RUN OMIT
# -L adds a column for a label
kubectl get deployments -L app,tier
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
