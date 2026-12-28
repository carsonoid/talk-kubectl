package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/cluster-info/`
const script = `
# START RUN OMIT
kubectl cluster-info
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
