package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-labels/`
const script = `
# START RUN OMIT
# show all labels
kubectl get deployments --show-labels

# -L adds a column for a label
kubectl get deployments -L app,tier

# -l filters by label selector
kubectl get deployments -l tier=frontend

kubectl get pods -l app=web
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
