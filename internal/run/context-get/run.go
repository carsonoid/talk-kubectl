package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/context-get/`
const script = `
# START RUN OMIT
# list contexts
kubectl config get-contexts
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
