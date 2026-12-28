package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/context-current/`
const script = `
# START RUN OMIT
# show the active context
kubectl config current-context
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
