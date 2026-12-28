package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/version-client/`
const script = `
# START RUN OMIT
kubectl version
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
