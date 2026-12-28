package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/label/`
const script = `
# START RUN OMIT
kubectl label deployment web tier=frontend
kubectl get deployment web --show-labels
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
