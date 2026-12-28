package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/edit/`
const script = `
# START RUN OMIT
# TODO: non-interactive editor so this works under play
kubectl edit configmap demo
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
