package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-output-name/`
const script = `
# START RUN OMIT
# just the names
kubectl get pods -o name
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
